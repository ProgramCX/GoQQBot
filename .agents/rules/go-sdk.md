# Go SDK development rules

## Scope

These rules cover the SDK, its public entry points, and internal components. They address engineering design, code quality, and the experience of using the SDK. Keep protocol details, endpoints, events, fields, and business behavior in the relevant feature guides and official specifications.

**Must** marks a requirement. **Should** describes the default approach, which may change for a clear reason. **May** indicates an option. Bring existing code into line as you work on it. Keep unrelated refactoring out of the change.

## 1. Check the scope of a change

- Read `go.mod`, the README, relevant source files, tests, and CI configuration. Identify the minimum Go version, current usage, exported symbols, dependency direction, and resource lifetimes.
- Distinguish public contracts from implementation details. Check both source and behavioral compatibility when changing exported symbols, defaults, error types, concurrency guarantees, startup, or shutdown.
- Verify a bug fix with a reproduction. Never hide regressions by removing tests, weakening assertions, or accepting a wider range of errors.
- Keep the module path, minimum Go version, license, and release process unchanged unless the task explicitly calls for a change. Avoid unrelated refactors and large frameworks.
- Prefer the standard library and existing dependencies. Justify each new dependency and check its maintenance status, license, transitive dependencies, and upgrade costs.

## 2. Package responsibilities and dependencies

`pkg/goqqrobot` assembles the bot. `pkg/config` loads configuration, `pkg/api` provides clients, `pkg/message` handles message data and operations, and `shared/types` holds shared types. Internal implementations include `internal/adapter`, `internal/core`, and `internal/foundation`. Follow these boundaries for new work. Leave existing code in place unless a move solves a concrete problem.

- Keep the public entry point simple and give each internal component one responsibility. Make dependencies between adapters, core processing, external communication, configuration loading, and infrastructure explicit. Keep the public API independent of internal implementation choices.
- Pass configuration and dependencies into the core at assembly time. Keep file access, environment lookups, global singletons, and hardwired external connections out of reusable core logic.
- Separate parsing configuration from using it. File loaders may offer convenience. Core constructors should accept in-memory configuration for embedding, testing, and running multiple instances.
- Ordinary callers must be able to use the SDK without importing `internal`, handling internal types, or relying on global state. Reserve `shared/types` for stable types with multiple consumers.
- Group packages by responsibility and stability. Choose short, specific names. Avoid catch-all packages such as `util`, `common`, and `base`. Resolve cycles by revisiting responsibilities instead of adding a general-purpose abstraction.
- Isolate transport, authentication, and scheduling implementations behind stable contracts. Convert data at package boundaries. Keep external response models and third-party types out of unrelated layers.
- Public entry points assemble components. The core depends on the smallest contracts it needs, and adapters implement them. The core must not import public entry points. Avoid mutual dependencies between subpackages.
- Introduce a small interface when a dependency needs to be replaceable. Define it in the consuming package with just the required methods. Avoid creating a matching public interface for every struct. Return concrete types by default so future changes can extend them.
- Inject dependencies through explicit constructor arguments or a small set of options. Avoid service locators, implicit registries, and mutable package globals. Treat completed configuration as read-only. Never retain a caller's mutable object and change it behind the caller's back.

## 3. Design public APIs for callers

- Give common tasks a clear sequence for construction, registration or invocation, startup, and shutdown. Expose optional behavior through consistent configuration or options. Keep internal assembly order private.
- Validate obvious mistakes in constructors and identify the field in each error. Return `(*T, error)` only when construction can fail. Document safe, bounded, predictable defaults.
- Pass a few required arguments directly. For many optional settings, choose a config struct or functional options. Avoid long argument lists, ambiguous booleans, and competing configuration styles in one package.
- Use consistent names, argument order, zero values, errors, and shutdown methods for the same concept. Follow Go naming conventions, avoid package-name repetition, and spell initialisms consistently.
- For a cancellable operation, take `context.Context` as the first parameter, named `ctx`. Pass it to every relevant blocking step. Keep request contexts out of long-lived objects.
- Return errors for ordinary input, configuration, network, and callback failures. Reserve `panic` for exceptional conditions. Public methods must make synchronous and asynchronous behavior clear. Avoid hidden background work and unexpected side effects.
- Callers close injected resources by default. The SDK must provide a way to close resources it creates. For reusable or mutable return values, buffers, and configuration, specify when the SDK copies data and when it borrows it.
- Preserve compatibility across function signatures, interface methods, field meanings, defaults, error matching, and lifecycle behavior. Prefer compatible extensions. Document migrations for deprecated symbols and allow a reasonable transition period.
- Provide short, compilable examples that callers can copy. Show construction, cancellation, error handling, and shutdown. Keep advanced options optional for basic use.
- Share the core implementation between convenience functions and customizable entry points so defaults, errors, and lifecycle behavior stay consistent. Convenience functions may provide defaults. Callers should be able to replace key dependencies without duplicating SDK initialization.

## 4. Go conventions

- Run `gofmt` and follow existing names and file organization. Use consistent initialisms and avoid repeating the package name in exported symbols. Keep receiver names short and consistent. Use the same receiver kind across a type unless there is a reason to mix pointer and value receivers.
- Prefer straightforward control flow, early returns, and standard library types. Use reflection, complex generics, or additional layers only when they reduce real duplication or coupling.
- Define consistent behavior for nil, empty collections, and zero values. When an omitted field differs from an explicit zero, represent that distinction directly. Never infer intent from an implicit zero value.
- Document whether returned maps, slices, pointers, or other mutable members share internal state. Copy retained values at boundaries when necessary to protect SDK state from caller mutations.
- Propagate meaningful errors. Explain any deliberate omission. Never return success for a failed operation or replace error propagation with logging.

## 5. Lifecycle, state, and concurrency

- Define each stateful object's transitions. Document what callers can do after construction, when startup occurs, whether startup can repeat, whether shutdown is idempotent, what calls return after shutdown, and how partial initialization is cleaned up. Keep documentation and implementation consistent.
- Specify whether calls, registration, and shutdown can run concurrently on the same instance. Protect all shared mutable state. Release locks before I/O, user callbacks, or potentially long waits.
- Bound background goroutines, queues, and caches and define when they stop. Specify what happens to submissions when the queue is full, shutdown begins, or a context is canceled. Never silently discard work or block indefinitely.
- Shutdown should stop accepting work, finish or cancel in-flight work, and release SDK-owned resources. Give each step a testable timeout or cancellation mechanism. Provide explicit cleanup even when using finalizers or process signals.
- Isolate instances. Package initialization should avoid network requests, credential reads, goroutine startup, logging, and changes to the global default client.
- Define callback ordering, concurrency, failure handling, panic recovery, and exit behavior. Run callbacks synchronously unless asynchronous execution serves a specific need. Prevent an unexpected callback failure from terminating the process.

## 6. Errors, diagnostics, and security

- Name the failed operation and preserve its cause with `%w`. Expose stable errors through `errors.Is` or `errors.As` so callers can branch without parsing messages.
- Distinguish cancellation, deadline expiry, shutdown, invalid input, and external failures. When both the result and error can be non-nil, document which parts of the result remain usable.
- Return errors to callers and let them control logging. Avoid logging the same error at multiple layers or writing directly to a global logger or standard output. Optional diagnostics should be silent by default and independent of any particular logging framework.
- Keep credentials, secrets, and sensitive payloads out of errors, logs, formatted output, and examples. Avoid `%+v` on structs that might contain sensitive fields. Apply consistent redaction at the boundary.
- Validate external input before it enters the core. Enforce stable constraints while allowing valid future extensions. Bound reads, caches, queues, retries, and wait times.

## 7. Comments and documentation

- Give each public package a comment beginning with `Package <name>`. Describe its purpose, primary entry points, and important concurrency or lifecycle constraints.
- Write Go doc comments for exported types, functions, methods, constant groups, and exported fields with non-obvious semantics. Start with the identifier and explain the contract and limitations. Avoid restating a name or narrating each line.
- Where relevant, cover valid ranges, nil and zero values, defaults, partial results on error, cancellation, concurrency, resource ownership, call order, behavior after shutdown, and compatibility.
- Use internal comments to explain invariants, synchronization, edge cases, trade-offs, and external constraints. Omit commentary on obvious assignments and control flow.
- **Keep every English explanatory comment in the source and put its Chinese translation immediately below each English line.** This includes package comments, Go doc comments, internal and end-of-line comments, tests, and examples. Translate multiline comments line by line. Preserve meaning, terminology, and Go identifiers. Existing Chinese-only comments may stay in Chinese.
- Preserve the exact semantics, placement, and adjacency of compiler and tool directives such as `//go:build`, `//go:generate`, `//line`, `//export`, `//nolint`, and cgo preambles. Do not translate directives or treat URLs, protocol strings, or test payloads as comments.
- Update comments and translations whenever behavior changes. Remove stale TODOs, large blocks of commented-out code, and examples that no longer match the signature.
- A `TODO` should identify the task and its trigger or tracking issue. A `Deprecated:` notice should identify the replacement and migration path. Use a short example for a contract that is easy to misuse.
- Write README instructions and examples for external consumers without relying on `internal` packages. Update relevant guides and migration notes with each feature change.

The following signature illustrates how to document shutdown behavior and cancellation.

```go
// Shutdown stops accepting new work and waits for accepted work to finish.
// Shutdown 停止接收新工作，并等待已接受的任务结束。
// Cancellation returns ctx.Err(); repeated calls are safe.
// ctx 取消后返回 ctx.Err()；重复调用是安全的。
func (s *Service) Shutdown(ctx context.Context) error
```

## 8. Choosing design patterns

Choose the simplest approach that isolates a real source of change and is easy for callers to understand.

| Need | Approach | When and how to use it |
| --- | --- | --- |
| Assemble internal components | Constructors and a composition root | Centralize validation, dependency injection, and cleanup after partial initialization. Keep global dependency lookups out of components. |
| Replace an external dependency or use a test double | Small interface and adapter | Define only the methods the consumer needs. Use a concrete type for a single implementation that needs no replacement. |
| Switch among processing strategies | Strategy | Inject a strategy when behavior varies by configuration or use case. Make the default clear and avoid layers of interfaces for a single branch. |
| Simplify common operations | Facade | Offer a few stable entry points and delegate to components with separate responsibilities. |
| Combine steps or callbacks | Handler chain or middleware | Use when composition, ordering, and short-circuiting matter. Define execution order, cancellation, and error propagation. |
| Configure optional behavior at construction | Config object or functional options | Choose one approach when there are many options. Define conflict handling, defaults, and validation timing. |
| Release resources and stop work | Explicit lifecycle | Expose `Close` or `Shutdown(ctx)`. Avoid hidden background cleanup and global hooks. |

Avoid speculative abstract factories, general-purpose event buses, reflection-based registries, and layers of wrappers. Before adding a pattern, explain what can change independently, how it simplifies the caller's work, and how failures and shutdown propagate.

## 9. Testing and delivery

- Use Go's `testing` package and existing project tools. Test public behavior and boundary cases. Cover the original failure and important error paths when fixing bugs.
- Prefer injected dependencies and local test doubles for unit tests. Avoid live services, real credentials, fixed ports, and long timing-sensitive `Sleep` calls. Cover cancellation, repeated shutdown, in-flight work, and races in concurrent code.
- Make examples compile and demonstrate recommended usage. Keep real secrets out of fixtures and separate integration tests from routine unit tests.
- After Go changes, run `gofmt` on the affected files, `go test ./...`, and `go vet ./...`. Run `go test -race ./...` for concurrency changes. Follow any additional CI requirements. Report a check as passed only after running it successfully.
- After documentation changes, check headings, links, terminology, examples, and consistency across rules. Summarize the changes, design rationale, actual verification results, and outstanding limitations.

## References

- [Official QQ Bot API v2 documentation](https://bot.q.qq.com/wiki/develop/api-v2/) and [QQ platform changelog](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html) describe the platform contract and its evolution. Keep specific protocol and business rules in the corresponding feature documentation.
- [go.mod](../../go.mod), the [README](../../README.md), and the existing [pkg](../../pkg/), [internal](../../internal/), and [shared](../../shared/) packages establish the repository layout and compatibility baseline.
