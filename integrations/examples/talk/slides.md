---
theme: default
favicon: /talk/before.png
title: C17 · Change window
colorSchema: light
fonts:
  provider: none
transition: none
wakeLock: false
download: true
layout: default
drawings:
  enabled: false
---

# Trace C17 to Access A

<img class="frame" src="/before.png" alt="Build 02 connects to A08." />

<!-- Confirm that A08 feeds Build 02. The NAS uses a different cable. -->

---
layout: default
---

# Unplug A08. Build 02 loses its link.

<CableReplay />

<!-- Replay the full change, or leave this frame up to discuss the outage. -->

---
layout: default
---

# Plug C17 into B08

<img class="frame" src="/after.png" alt="Access B now feeds Build 02 via B08." />

<!-- Verify connectivity from Build 02. Leave the NAS link intact. -->
