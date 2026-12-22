# Dispatch review

Use iso-topology to draw a 2.5D parcel network. Read the SVGs in ./brand/.
Match each service to its lowercase filename. Reserve kite.svg for the
designer and use dispatch.svg for the first draft.

- Store sends purchases to Orders. Orders sends delivery requests to Dispatch.
- Depot sends barcode scans directly to Dispatch.
- Dispatch assigns Fleet and separately records each shipment in Ledger.
- Fleet publishes location updates to Tracking.

These six arrows are the entire scope. Ledger is a database. Put Dispatch at
the center in lime, use violet for inputs and cyan for delivery and storage
on a midnight background. Use the white icons on dark faces. Keep labels
legible and check every arrowhead. Embed each SVG as a data URI. Save a
project with its layout and an SVG, reopen a copy without the brand folder
and compare. Leave the draft ready to edit in Studio.
