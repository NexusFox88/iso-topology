package nodecraft

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/NexusFox88/iso-topology/meshasset"
	"github.com/tetratelabs/wazero"
)

// A fresh guest instance per build prevents previous requests from leaking
// models or exhausting another request's scene budget. Bound concurrent guests.
var slots = make(chan struct{}, 2)

type Request struct {
	Name   string `json:"name,omitempty"`
	Recipe string `json:"recipe"`
	Brief  string `json:"brief,omitempty"`
}

// Build runs the verified standalone program supplied by the caller. It does
// not fetch, install, save, or mutate a project. The caller owns the returned
// validated asset and can atomically apply it through the editing layer.
func Build(ctx context.Context, program []byte, req Request) (meshasset.Asset, error) {
	if err := VerifyRuntime(program); err != nil {
		return meshasset.Asset{}, err
	}
	if len(req.Recipe) == 0 || len(req.Recipe) > MaxRecipeBytes || !utf8.ValidString(req.Recipe) {
		return meshasset.Asset{}, fmt.Errorf("node appearance recipe must be UTF-8 and between 1 and %d bytes", MaxRecipeBytes)
	}
	if len(req.Name) > 256 || !utf8.ValidString(req.Name) {
		return meshasset.Asset{}, fmt.Errorf("node appearance name is invalid")
	}
	if len(req.Brief) > meshasset.MaxRecipeBriefBytes || !utf8.ValidString(req.Brief) {
		return meshasset.Asset{}, fmt.Errorf("node appearance brief must be UTF-8 and at most %d bytes", meshasset.MaxRecipeBriefBytes)
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return meshasset.Asset{}, ctx.Err()
	}
	raw, err := run(ctx, program, req.Recipe)
	if err != nil {
		return meshasset.Asset{}, fmt.Errorf("node appearance generation failed: %w", err)
	}
	asset, err := meshasset.NewAsset(raw, req.Name, meshasset.Limits{Bytes: MaxResultBytes})
	if err != nil {
		return meshasset.Asset{}, fmt.Errorf("generated node appearance is unsupported: %w", err)
	}
	asset.Recipe = &meshasset.RecipeSource{Format: meshasset.RecipeFormat, Code: req.Recipe, RuntimeSHA256: RuntimeSHA256, Brief: req.Brief}
	return asset, nil
}

func run(ctx context.Context, program []byte, recipe string) ([]byte, error) {
	config := wazero.NewRuntimeConfig().WithMemoryLimitPages(MemoryPages).WithCloseOnContextDone(true)
	rt := wazero.NewRuntimeWithConfig(ctx, config)
	defer rt.Close(context.Background())
	compiled, err := rt.CompileModule(ctx, program)
	if err != nil {
		return nil, err
	}
	if len(compiled.ImportedFunctions()) != 0 || len(compiled.ImportedMemories()) != 0 {
		return nil, fmt.Errorf("node appearance runtime requested host access")
	}
	module, err := rt.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().WithStartFunctions())
	if err != nil {
		return nil, err
	}
	call := func(name string, args ...uint64) (uint64, error) {
		fn := module.ExportedFunction(name)
		if fn == nil {
			return 0, fmt.Errorf("node appearance runtime interface is incomplete")
		}
		values, e := fn.Call(ctx, args...)
		if e != nil {
			return 0, e
		}
		if len(values) != 1 {
			return 0, fmt.Errorf("invalid node appearance runtime result")
		}
		return values[0], nil
	}
	result := func() ([]byte, error) {
		ptr, e := call("forma_result_ptr")
		if e != nil {
			return nil, e
		}
		size, e := call("forma_result_len")
		if e != nil {
			return nil, e
		}
		failed, e := call("forma_result_is_err")
		if e != nil {
			return nil, e
		}
		if size > MaxResultBytes || ptr > 1<<32-1 {
			return nil, fmt.Errorf("node appearance result exceeds size limit")
		}
		data, ok := module.Memory().Read(uint32(ptr), uint32(size))
		if !ok {
			return nil, fmt.Errorf("invalid node appearance result memory")
		}
		if failed != 0 {
			message := string(data)
			if len(message) > 2048 {
				message = message[:2048]
			}
			return nil, fmt.Errorf("%s", strings.TrimSpace(message))
		}
		return append([]byte(nil), data...), nil
	}
	session, err := call("forma_session_new")
	if err != nil {
		return nil, err
	}
	ptr, err := call("forma_alloc", uint64(len(recipe)))
	if err != nil {
		return nil, err
	}
	memory := module.Memory()
	if memory == nil || ptr > 1<<32-1 || !memory.Write(uint32(ptr), []byte(recipe)) {
		return nil, fmt.Errorf("node appearance recipe allocation failed")
	}
	if _, err = call("forma_session_eval", session, ptr, uint64(len(recipe)), 0, 1); err != nil {
		return nil, err
	}
	observation, err := result()
	if err != nil {
		return nil, err
	}
	var evaluated struct {
		OK   *bool  `json:"ok"`
		Text string `json:"text"`
	}
	if err = json.Unmarshal(observation, &evaluated); err != nil {
		return nil, fmt.Errorf("invalid node appearance evaluation result")
	}
	if evaluated.OK != nil && !*evaluated.OK {
		return nil, fmt.Errorf("node appearance recipe rejected")
	}
	// Drop input allocation before exporting. Guest destruction covers every
	// failure path, including traps; no calls are attempted on a trapped guest.
	if fn := module.ExportedFunction("forma_dealloc"); fn != nil {
		if _, err = fn.Call(ctx, ptr, uint64(len(recipe))); err != nil {
			return nil, err
		}
	}
	if _, err = call("forma_session_export_scene", session); err != nil {
		return nil, err
	}
	return result()
}
