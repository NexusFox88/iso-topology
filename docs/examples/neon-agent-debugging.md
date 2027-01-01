---
title: "Neon Branching · One upload, two execution paths"
sidebarTitle: "Neon Branching"
description: "Follow an agent from a failed Postgres write in production to a successful replay on an isolated Neon branch."
mode: "wide"
---

<div className="iso-playback">
<video controls playsInline muted loop preload="none" width="100%" poster="/assets/neon/cover.png" aria-label="An upload times out in production. An agent reads the logs, branches the backend and repeats the upload successfully.">
  <source src="/assets/neon/avatar.mp4" type="video/mp4" />
</video>
<button type="button" className="iso-watch" hidden>Play · 13s</button>
</div>

[Download the editable project](/assets/plates/neon-avatar.isotopo.json) · [Isometric SVG](/assets/plates/neon-avatar.svg) · [Plan SVG](/assets/neon/plan.svg) · [MP4](/assets/neon/avatar.mp4)

In [Neon’s avatar example](https://neon.com/blog/debug-your-neon-backend-with-your-agent), the photo uploads but the profile update times out. The agent checks the logs, creates a branch and tests an index there. The green path shows the successful replay.

## Draw the same path twice

[![Two parallel upload paths with Logs, Agent and Branch between them.](/assets/neon/plan.png)](/assets/neon/plan.svg)

1. In [Studio](/guides/studio), open the project in plan view. Read the left column from the bucket up to Postgres.
2. Follow the middle column down. The dashed arrows mark where the agent starts investigating and where the replay begins.
3. Rename **Logs** to **Branch logs**. Switch to the isometric view and check that matching services still line up across the two branches.

The animation adds branch labels, platforms and a moving marker to the same eight connections.
