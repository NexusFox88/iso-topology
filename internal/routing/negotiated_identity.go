package routing

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// A saved solution is replayed rather than improved merely by reopening it.
// Any source, footprint, projection or reading-width change invalidates this
// whole-scene replay certificate; preferences remain available to local repair.
func isoRoutingIdentity(conns []*model.Connector, infos []scene.PartInfo, canvas *model.Canvas) string {
	type body struct {
		ID, Parent, Shape string
		W, D, H, X, Y, Z  float64
		Region            geometry.ScreenRegion
	}
	bodies := make([]body, len(infos))
	tx, ty := scene.PartsScreenOrigin(infos)
	for i, p := range infos {
		bodies[i] = body{p.Id, p.ParentID, p.Shape, p.W, p.D, p.H, p.OffWX, p.OffWY, p.OffWZ, PartBodyRegion(p, tx, ty)}
	}
	raw, _ := json.Marshal(struct {
		Connections []*model.Connector
		Bodies      []body
		Width       float64
	}{conns, bodies, model.RoutingDisplayWidth(canvas)})
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func planRoutingIdentity(conns []*model.Connector, rects []geometry.PlanRect, canvas *model.Canvas) string {
	raw, _ := json.Marshal(struct {
		Connections []*model.Connector
		Rects       []geometry.PlanRect
		Width       float64
	}{conns, rects, model.RoutingDisplayWidth(canvas)})
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

// Bind the stored geometry to the scene certificate. Corrupting an endpoint
// must invalidate replay even if the input document itself has not changed.
func replayHash(scene string, p model.RoutePreference) string {
	p.SceneHash = ""
	raw, _ := json.Marshal(p)
	return fmt.Sprintf("%s:%x", scene, sha256.Sum256(raw))
}
func validReplay(p model.RoutePreference) bool {
	return len(p.SceneHash) == 129 && p.SceneHash == replayHash(p.SceneHash[:64], p)
}
