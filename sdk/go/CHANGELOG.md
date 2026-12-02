## 0.13.0 (2026-12-02)

### Breaking changes

`CommandStep.Concurrency` is now `*buildkite.CommandStepConcurrency` instead of `*int`, because concurrency accepts an object as well as an integer. Update existing assignments:

```go
// Before
Concurrency: &limit,

// After
Concurrency: &buildkite.CommandStepConcurrency{Int: &limit},
```

Code that reads the field must check `Int` for an integer or `CommandStepConcurrency` for an object. The serialized integer syntax is unchanged, and JSON decoding supports both forms.

### 🩹 Fixes

- **deps:** update module github.com/stretchr/testify to v1.12.1 ([#348](https://github.com/buildkite/buildkite-sdk/pull/348))
- **deps:** update module github.com/stretchr/testify to v1.12.0 ([#345](https://github.com/buildkite/buildkite-sdk/pull/345))

### Changes

- Decode Go concurrency from JSON and document the type change ([e991465](https://github.com/buildkite/buildkite-sdk/commit/e991465))
- Add block step submit to SDKs and fix type generation ([3a96666](https://github.com/buildkite/buildkite-sdk/commit/3a96666))
- Update release mechanisms ([74e72f5](https://github.com/buildkite/buildkite-sdk/commit/74e72f5))
- Remove duplicated SDK states ([9b8314d](https://github.com/buildkite/buildkite-sdk/commit/9b8314d))

### ❤️ Thank You

- Joe Coleman
- Meghana Thota