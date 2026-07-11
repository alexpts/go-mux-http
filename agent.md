# go-mux-http — agent harness (ChatGPT 5.6)

## Mission

Maintain a small, fast HTTP multiplexer for Go **1.26+**. Prefer clear,
allocation-conscious code and small, compatible changes over new abstractions.

## Public HTTP contract

- `mux.App` is an `http.Handler`: `*App` must implement
  `ServeHTTP(http.ResponseWriter, *http.Request)`.
- Preserve compatibility with the standard `net/http` ecosystem: an `App` must
  be usable wherever an `http.Handler` is accepted (including `http.Server`).
- Handlers compose by calling `app.ServeHTTP(w, r)` to continue the layer chain.
  Preserve the request context when doing so; the runner stored in the context
  must be reused, not acquired a second time.
- Do not mutate shared request state. URI parameters exposed through
  `GetUriParam`/`GetUriParams` are request-scoped; `GetUriParams` returns a copy.
- Keep the `sync.Pool` lifecycle sound: a top-level request acquires and releases
  one runner; nested `ServeHTTP` calls reuse it; release resets it before pooling.
- Configure layers before serving requests. Treat concurrent mutation of the
  layer store as unsupported unless the change explicitly adds synchronization.

## Work loop: spend tokens and CPU deliberately

1. Inspect only the affected package(s), their tests, and the exported contract.
   Do not read or rewrite unrelated code.
   Never inspect, search, or modify `docs/` (including `docs/package.json`)
   unless the user explicitly asks to work in that directory.
2. Before changing performance-sensitive code, capture a benchmark baseline for
   the affected benchmark(s):

   ```sh
   go test ./mux/tests -run '^$' -bench 'BenchmarkAppServeHTTP_' -benchmem -count=5 > /tmp/go-mux-http.before.txt
   ```

3. Make the smallest correct change. Add or update focused tests for changed
   behavior, error paths, nesting, and HTTP compatibility where relevant.
4. Format changed Go files with `gofmt -w <changed-files>`.
5. Run tests narrowly first. For each changed package, use for example:

   ```sh
   go test ./mux ./mux/layer ./mux/layer/runner
   ```

   Substitute this list with only the packages affected by the edit. Run the
   full suite when public behavior, shared contracts, multiple packages, or
   dependencies changed:

   ```sh
   go test ./...
   ```

6. After every code edit, run relevant benchmarks. For a `ServeHTTP`, routing,
   resolver, runner, layer-store, allocation, or pooling change, rerun the same
   benchmark selection and compare it with the baseline:

   ```sh
   go test ./mux/tests -run '^$' -bench 'BenchmarkAppServeHTTP_' -benchmem -count=5 > /tmp/go-mux-http.after.txt
   benchstat /tmp/go-mux-http.before.txt /tmp/go-mux-http.after.txt
   ```

   Expand the `-bench` expression for changed build benchmarks. If `benchstat`
   is unavailable, say so and show a concise before/after comparison of
   `ns/op`, `B/op`, and `allocs/op`; do not claim a performance result without a
   baseline. Report both regressions and improvements in the final response.

## Verification and reporting

- Never use `-run` to skip tests except with `-run '^$'` for benchmark-only
  commands.
- Do not run benchmarks for documentation-only changes. For ordinary code
  changes with no relevant benchmark, state that no applicable benchmark exists.
- Keep benchmark commands deterministic: no parallel benchmark runs and no
  unrelated background load where avoidable.
- Final response: name changed files, list the exact test command(s), and give a
  short benchmark diff (or why no comparison was possible). Mention any
  unverified assumption or compatibility risk.

## Harness maintenance

- Improve this `agent.md` during work when a repeated failure mode, missing
  verification step, or clearer low-cost workflow becomes evident.
- Keep such edits narrow, concrete, and specific to this repository. Remove
  superseded or redundant guidance rather than accumulating general advice.
- Do not silently change the public HTTP contract, Go-version requirement, or
  verification standard in this harness. Report every harness edit with the
  reason in the final response.
