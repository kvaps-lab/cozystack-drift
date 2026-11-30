# DIRECTION

Where this fork is going. A living summary: rewrite freely as themes move, never delete the file. Details live in `EVOLUTION.md`.

## 1. One self-configuring plunger manager

Stop shipping one binary, image, chart and deployment per small reconciler. The two "plunger" controllers (flux-plunger draining uninstall fences off HelmReleases, kubeovn-plunger watching ovn-central) merge into a single `cmd/plunger` controller manager that runs each reconciler only when the API it consumes is served, so one deployment fits any cluster shape.

Done: `internal/plunger` (API discovery + `--controllers` resolution with loud failure modes) and the unified `cmd/plunger` main; unit tests for the selection logic; `packages/system/plunger` chart (deployment with the drain-timing contract, union RBAC, service account, service, capability-gated VMPodScrape, uninstall-fence cleanup hook, helm-unittest suites, image build).

Next: flip the platform bundles to `cozystack.plunger` (merge the two PackageSources and their test fixtures, move the kubeovn scrape/alerts from monitoring-agents, refresh `hack/select-install.sh`), then delete the two old charts, binaries and images.

## 2. Contract honesty

Close the gaps between what a doc comment promises and what the code does. A mature, well-tested tree hides small honest bugs exactly there.

Done: `internal/sse` honored `IndexPath: ""` as "disable the index page" after the coercion that made it impossible was removed; the dead duplicate `es.onmessage` handler and its unread `_acc` accumulator are gone from the index page JS, with a regression test counting registered handlers.

Next: keep sweeping for documented-but-unimplemented options and dead scaffolding (the kubeovn main's unused webhook server was one).

## 3. A composition template for small controllers

If the plunger unification works, it becomes the pattern for how small Cozystack controllers compose — API-gated reconcilers in one manager instead of a new binary+chart+image+deployment per reconciler.

Done: nothing yet; depends on theme 1 proving out in the charts.

Next: after the cutover, evaluate the next pair of tiny controllers (candidates: the smallest reconcilers under `internal/controller`) for the same treatment.
