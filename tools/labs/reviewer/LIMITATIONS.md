# What the reference checks cover

This kit was prepared by the iso-topology maintainers. A successful replay
checks fixed files. An independent review requires your own observations.

- AWS adds SQS Jobs → SQS DLQ while preserving four positions. The edge
  represents a redrive policy after repeated unsuccessful receives. The
  checks inspect the supplied Axoview and FossFLOW files and run the local
  iso-topology CLI. They do not operate either web editor or deploy AWS.
- The queue exercise preserves five positions and four routes. One connection
  becomes two. Look for a route clearance warning in the reference diagram.
  Review reports changes even when it exits successfully. The test compares
  the endpoints to the intended business flow separately.
- In queue/moved-worker the saved x moves one unit, but the source fixes the
  rendered position. In wrong-target the endpoint becomes Postgres while
  the count stays six. In detour the Client → API route gains four bends.
- Kite checks seven embedded SVG marks per project in a fresh directory
  without the brand folder. The CLI replay does not operate Studio, enforce
  network isolation or assess contrast. Inspect the white marks on violet.
- No user study, speed ranking or model success rate can be inferred.
  Source material and artwork are covered by the individual folders' LICENSE
  and README files. Third-party interfaces and trademarks remain their owners'.
