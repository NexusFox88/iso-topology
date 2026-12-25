package review

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	iso "github.com/NexusFox88/iso-topology"
)

type inlinePair struct {
	Before json.RawMessage `json:"before"`
	After  json.RawMessage `json:"after"`
	Expect json.RawMessage `json:"expect"`
}

func decodePair(input []byte) (inlinePair, error) {
	var request inlinePair
	d := json.NewDecoder(bytes.NewReader(input))
	d.DisallowUnknownFields()
	if err := d.Decode(&request); err != nil {
		return inlinePair{}, err
	}
	if _, err := d.Token(); err != io.EOF {
		return inlinePair{}, fmt.Errorf("expected one comparison request")
	}
	if !bytes.HasPrefix(request.Before, []byte("{")) || !bytes.HasPrefix(request.After, []byte("{")) {
		return inlinePair{}, fmt.Errorf("before and after must be inline project objects")
	}
	return request, nil
}

// Evaluate only accepts inline project objects. Studio and MCP never resolve
// file names from a comparison request.
func Evaluate(ctx context.Context, input []byte) (any, error) {

	request, err := decodePair(input)
	if err != nil {
		return nil, err
	}
	if len(request.Expect) == 0 {
		return Compare(ctx, request.Before, request.After)
	}
	return Verify(ctx, request.Before, request.After, request.Expect)
}

// CompareDrawings keeps both scene results from the same read-only replay as
// the report. Studio can then project the drawings without re-running layout.
func CompareDrawings(ctx context.Context, input []byte) (any, [2]iso.DesignResult, error) {
	var pair [2]iso.DesignResult
	req, err := decodePair(input)
	if err != nil {
		return nil, pair, err
	}
	a, err := replay(ctx, req.Before, &pair[0])
	if err != nil {
		return nil, pair, fmt.Errorf("before: %w", err)
	}
	b, err := replay(ctx, req.After, &pair[1])
	if err != nil {
		return nil, pair, fmt.Errorf("after: %w", err)
	}
	if len(req.Expect) == 0 {
		return compareSnapshots(a, b), pair, nil
	}
	rules, err := parseExpect(req.Expect)
	if err != nil {
		return nil, pair, fmt.Errorf("expect: %w", err)
	}
	v, err := verifySnapshots(a, b, rules)
	return v, pair, err
}
