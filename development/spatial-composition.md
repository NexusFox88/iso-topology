# Explicit spatial composition

`internal/render.RenderCompositeWithVisibility` remains an explicit experiment.
`RenderComposite` and ordinary node defaults do not enable it. A successful
physical visibility report does not establish publication-quality composition.

The scene capability check accepts supported opaque boxes, rendered rounded
footprints, triangular/hexagonal/octagonal prisms, cylinders and model meshes.
Unsupported effects or materials retain the existing scene compositor with an
explicit reason. A semantic bounding box is not substituted for an unsupported
physical surface.

Cylinder collision queries intersect an analytic circular extrusion. The radius
is derived from the actual rendered ellipse (`width / sqrt(6)` in world space),
including when its footprint extends beyond an authored narrow depth. Surface
contacts and isolated tangencies are not positive-length interior occupancy.
Visibility uses inscribed facets with at most 0.005 world units of radial error.
The original SVG ellipses and arcs remain the painted primitives; no facet seams
are introduced.

`ConnectorSpatialVisibility.SurfaceError` (`surface_error`, omitted when zero)
is the maximum world-space curve approximation error for the participating
scene. This is an additive observation field. It is separate from the existing
screen-space `BoundaryError` used for stroke approximation. Neither number is a
universal pixel-error guarantee at silhouettes, arbitrary zooms or tangent view
rays. Analytic viewing-ray tests check cylinder occlusion away from the declared
boundary band; raster review is still required for final output.

Standalone `iso_text` and `title` parts are annotation ink, not solids. They keep
their renderer identities and original markup, paint after physical bodies and
connectors, and contribute neither body occlusion surfaces nor interior collision
intervals. The clipped fallback also retains this order and commits actual paint
ranks to route observations. This does not certify body-embedded text or image
ink: such bodies still retain their existing locked relative paint order.

Painter comparisons retain a bounded work budget. Whole-primitive bounds are
cached once, and each convex subtraction uses the already computed overlap
rather than repeatedly subtracting an entire curved outline. Budget exhaustion
is reported as clipped composition; it is not relabeled as successful painter
ordering. The complex generated inference case still exceeds that budget, so it
remains an acceptance failure for promoting this experiment into the advanced
appearance default.
