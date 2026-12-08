---
title: "Multi-tenant SaaS: shared entry, separate tenant data"
sidebarTitle: "Tenant isolation"
description: "An editable SaaS architecture with a shared identity and routing layer, dedicated tenant workloads and databases, and concrete cross-tenant access checks."
---

Which parts of your SaaS are shared, and which belong to one tenant? Start with that question before drawing another application box. This example gives two tenants a shared gateway and identity service, with separate workload and data groups.

[Use this with your agent](/guides/start-from-gallery#tenant-isolation) · [Download template](/assets/gallery/tenant-isolation.yaml) · [Full SVG](/assets/cases/saas-tenant-isolation.svg) · [PNG](/assets/cases/saas-tenant-isolation.png)

![Shared requests and identity lead to two independent tenant workloads and databases](/assets/cases/saas-tenant-isolation.svg)

## Read the boundaries

The gateway checks identity and tenant context, then selects the authorized workload. Teal and clay platforms identify Tenant A and Tenant B. Each workload accesses its own database. Arrows show logical calls; token exchange and response messages are outside this view.

The platforms represent intended application and data ownership. They do not establish that network policies, database credentials or authorization code enforce that ownership. A real implementation needs those checks at every tenant-sensitive operation.

AWS's [targeted isolation guidance](https://docs.aws.amazon.com/wellarchitected/latest/saas-lens/targeted-isolation.html) describes combining shared and isolated parts of a SaaS. This teaching model uses that distinction without prescribing a cloud provider.

## Review the uncomfortable requests

| Request | Expected handling | Evidence to collect |
| --- | --- | --- |
| Tenant A asks for its own record | A's workload uses A's data credentials | Tenant context and data-access trace |
| Tenant A changes a URL to a B record ID | Authorization denies access | A test with an authenticated A user and a B identifier |
| Background work resumes later | The job retains validated tenant context | Job payload, execution identity and tenant-scoped credentials |
| A user belongs to multiple tenants | The selected tenant must be in their authorized membership | Membership and active-tenant checks |

Choose where tenant context is established, how it is propagated and which layer enforces each boundary. Keep quota and noisy-neighbor concerns in the review even when storage is separate.

## Make the next change

Ask your agent to add Tenant C with its own workload and database, preserving the shared gateway and the existing tenant positions. Inspect the new branch: it should terminate in C's resources without creating an edge to A or B's data.

The [ready-to-paste request](/guides/start-from-gallery#tenant-isolation) includes installation and the template URL. To open the downloaded template locally:

```bash
isotopo validate tenant-isolation.yaml
isotopo serve tenant-isolation.yaml
```

Use the [local installation guide](/getting-started/01-install) first if the command is unavailable. For shared identities across several diagrams, see [keeping views consistent](/guides/keep-diagram-views-consistent). [Back to the Gallery](/gallery).
