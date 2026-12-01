# plunger

One controller manager running every plunger reconciler the cluster supports, gated on the API each consumes being served (internal/plunger), so the same deployment fits any cluster shape.

The flux reconciler recovers a HelmRelease stuck with `has no deployed releases`: it suspends the release, records the revision it is about to reclaim in the `flux-plunger.cozystack.io/last-processed-version` annotation, deletes that stale Helm storage Secret, and unsuspends. While a release is suspended for recovery it also carries the finalizer `flux-plunger.cozystack.io/uninstall-fence`, which holds a delete that arrives mid-recovery until helm-controller has run the Helm uninstall; a delete held this way for more than ten minutes raises an `UninstallFenceHeld` Warning on the HelmRelease.

The kubeovn reconciler watches the ovn-central Deployment in `kubeOVNNamespace`, execs into its pods to collect OVN southbound and northbound cluster state, and exposes it as metrics (`ovn_member_connected`, `ovn_member_last_msg_ms`, `ovn_member_index_gap`, and the rest scraped from the metrics port). It runs only where the Kube-OVN API is served; on a cluster without Kube-OVN the manager runs the flux reconciler alone. The OVN health alerts that used to ship with monitoring-agents (`OVNMemberNotConnected`, `OVNFollowerStale`, and the rest of that rule group) now render from this chart, gated on the VictoriaMetrics operator API being served, alongside the pod scrape.

`--controllers` defaults to `auto`: the manager discovers which group-versions the API server serves and runs exactly the reconcilers whose APIs are present, failing to start when nothing it knows is served. Neither reconciler crashes on an API the cluster lacks, because an unserved API never gets an informer.

When plunger stops it gives up the fences the flux reconciler holds itself, within its termination grace period (`shutdownGracePeriodSeconds`, 90 by default, accepted between 40 and 140): its manager is given 10 seconds to stop, and the drain 25 seconds less than the grace period. A single writer meanwhile is kept by leader election: the old pod holds its Lease through the drain without giving it up, so a new pod waits for it to run out before it acts. Uninstalling this chart releases whatever fences are left: a pre-delete hook stops plunger, waits out its grace period, and lifts any remaining suspension and fence, failing the uninstall (so helm-controller retries it) rather than leaving a fence nothing would remove. See `templates/uninstall-fence-cleanup.yaml` for the full contract.

Fenced releases can be listed with:

```bash
kubectl get helmreleases.helm.toolkit.fluxcd.io --all-namespaces --output go-template='{{range .items}}{{$ns := .metadata.namespace}}{{$name := .metadata.name}}{{range .metadata.finalizers}}{{if eq . "flux-plunger.cozystack.io/uninstall-fence"}}{{$ns}}/{{$name}}{{"\n"}}{{end}}{{end}}{{end}}'
```

To release one by hand, after confirming its uninstall has run or is not wanted, remove the finalizer at the position `INDEX` it has in `metadata.finalizers`; the `test` operation makes the patch fail rather than remove another finalizer if the list has changed:

```bash
kubectl patch helmrelease NAME --namespace NAMESPACE --type json --patch '[{"op":"test","path":"/metadata/finalizers/INDEX","value":"flux-plunger.cozystack.io/uninstall-fence"},{"op":"remove","path":"/metadata/finalizers/INDEX"}]'
```
