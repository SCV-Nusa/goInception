# third_party/etcd

Vendored from [etcd-io/etcd](https://github.com/etcd-io/etcd) tag `v3.3.27`, used via:

```go
replace github.com/coreos/etcd => ./third_party/etcd
```

## Why

Upstream goInception pins `google.golang.org/grpc` to `v1.29.1` because older etcd
`clientv3` depends on removed gRPC APIs (`WithBalancerName`, custom balancer types).

This tree is patched so goInception can build against modern gRPC (`v1.82.1`):

- `clientv3/client.go`: dial via `passthrough` resolver; custom etcd balancer removed
- `clientv3/endpoint_util.go`: local parse/dial helpers
- `clientv3/credentials/credentials.go`: no longer imports `clientv3/balancer/resolver/endpoint`
- Nested `vendor/` removed; dependencies come from the parent module

Archery SQL-audit deployments typically do not configure etcd endpoints; the client
still compiles for TiDB-era imports (`ddl` / `domain` / `owner`).
