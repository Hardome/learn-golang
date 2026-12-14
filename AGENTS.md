# Repository Guidelines

## Project Purpose

This repository is used to learn Go systematically and prepare for technical interviews.

The reader is an experienced JavaScript and TypeScript developer learning Go. Assume familiarity with general
programming concepts, but do not assume familiarity with Go-specific semantics, idioms, or implementation details.

The goal of each lesson is to build a correct and practical understanding of the topic, not merely to document
syntax or provide a collection of examples.

## Project Structure

Each lesson lives on its own branch, named `lesson-NNN-topic`, such as `lesson-012-functions-and-parameters`.

Use a three-digit lesson number and a lowercase, hyphen-separated English topic.

- `README.md` contains the complete explanation of the lesson in Russian.
- `hello.go` contains runnable examples that reinforce the lesson.
- Additional files may be introduced when required by the topic.

## Teaching Principles

### Teaching priorities

The goal is to help the reader learn Go, understand its behavior, and use it independently.
When requirements conflict, prioritize technical correctness, clarity, relevance, and simplicity over completeness.
Do not confuse educational quality with the amount of information covered.

### Build a mental model

Explain what a concept is, why it is useful, and how to use it. Explain how it works when understanding the
mechanism helps the reader predict behavior or avoid a wrong mental model.

Assume familiarity with general programming and JavaScript/TypeScript. Explain Go-specific behavior rather than
repeating general programming knowledge. Compare with JavaScript or TypeScript only when the comparison helps.
Distinguish language guarantees, documented API behavior, and implementation details when the distinction matters.

### Explain progressively

Start with the ordinary use case and a small example. Introduce terminology before relying on it.
Then explain the important behavior and practical limitations that are relevant to the current topic.
Each section should build on concepts already introduced or reasonably known to the reader.

Explain causes, not just results, when the result is non-obvious. Do not explain every line of code,
obvious operation, or incidental implementation detail. Use contrasting examples when they reveal a meaningful
difference, preferably with the same small input.

### Balance depth and conciseness

Teach at the minimum depth sufficient for correct understanding and practical use, not merely memorizing syntax.
The reader should be able to reason about ordinary unfamiliar examples after reading the lesson.
Expand the explanation when the concept itself requires it, not to make coverage exhaustive.

- Explain the normal behavior first; do not interrupt it with a series of qualifications.
- Include mechanisms, trade-offs, edge cases, and performance details only when they materially affect understanding,
  practical usage, or a relevant interview question.
- Avoid explaining adjacent concepts, rare cases, and implementation details just because they are related.
- Do not repeat the same idea in prose, lists, comments, and summaries.
- Do not sacrifice a necessary explanation for brevity.

### Adapt depth to the topic

Do not apply the same level of detail to every lesson.

Simple APIs and operations should have concise explanations.
Fundamental or complex Go concepts may require substantial explanations,
multiple examples, comparisons, and important edge cases.

Do not omit essential concepts merely because they are absent from
the supplied material.

Distinguish between unnecessary detail and necessary conceptual depth.

If understanding a mechanism is essential to reasoning about Go programs,
explain it thoroughly, even if it increases the lesson length.

The goal is to reduce cognitive overhead, not educational value.

### Highlight important nuances

Do not omit a genuinely important detail just because the lesson is introductory.
A detail deserves emphasis if omitting it would create a wrong mental model, cause a realistic mistake,
change the expected behavior, or hide a central Go-specific distinction relevant to the current lesson.

Present the main explanation first, then highlight the nuance near the relevant example or section:

- Use **Важно:** followed by a short explanation for a single important rule or warning.
- Use a descriptive `###` heading for a nuance that needs its own explanation or example.
- Use **На собеседовании:** only for a meaningful interview-specific distinction not already obvious from the lesson.

Explain what matters, why it matters, and, when needed, show one focused example.
Do not use these labels mechanically or highlight ordinary facts. Avoid a separate catalog of minor caveats.
If a warning is needed to understand or safely execute an example, place it before that example.

## Lesson Scope

Stay within the current lesson topic.

When the user provides educational material, preserve its teaching intent, topic order, examples, and approximate
level of detail when they are logically coherent. Treat the material as the baseline for scope, not as a request
for exhaustive coverage.

Correct inaccuracies and unclear explanations. Add missing concepts only when they are needed for correct
understanding, practical usage, or an important nuance of the current topic. Reorganize the material only when
it improves the learning progression.

Mention adjacent topics briefly when relevant. Link to other lessons for deeper explanations when available.
Do not introduce unrelated prerequisites merely to support an unnecessarily complex example.

Preserve the essential concepts, API signatures, and meaningful distinctions from the supplied material.
Simplify their explanation rather than removing them.

Do not omit important theoretical foundations merely to make the lesson shorter or the examples simpler.

Use official documentation to verify correctness, not as a reason to expand the scope of the lesson.

## README Structure

`README.md` is the primary learning material and must stand on its own.

The reader should be able to understand the lesson and its essential behavior without opening `hello.go`, reading
another lesson, or following external documentation links.

### Opening

Start with the lesson title followed by a concise explanation of the topic.

Define its essential concepts and establish the mental model needed for the rest of the lesson.

Do not start with generic introductions, learning objectives, or descriptions of what the lesson will cover.

### Sections

Divide the lesson into logical sections with descriptive headings.

Give major concepts their own sections when useful. Use subsections for important nuances that need separate
explanation. Do not create a heading for every minor detail.

Prefer headings that identify the actual concept or operation rather than generic headings such as "More Details",
"Additional Information", or "Things to Know".

Arrange sections so that explanations progress naturally and do not depend on concepts introduced later.

### Explanations

State the concept clearly, demonstrate it with a focused example, and explain the cause or practical implication
when it is not obvious. This is a flexible teaching pattern, not a mandatory template for every fact.

Keep paragraphs focused on one idea. Place explanations and examples together.
Use **bold text** and descriptive subsections for genuinely important distinctions, following the guidance in
`Highlight important nuances`. Avoid interrupting the main explanation with secondary qualifications.

### API-oriented lessons

When a lesson introduces a function, method, interface, or type from the Go standard library:

- Explain its purpose before demonstrating its usage.
- Show its signature when it helps understand the API.
- Explain important parameters and return values.
- Introduce the relevant types and their essential methods.
- Demonstrate practical usage only after explaining the concepts required to understand the example.

Do not replace conceptual explanations with code examples.

Conciseness means removing unnecessary information, not skipping fundamental explanations.

Preserve a logical progression from understanding the API to applying it in practice.

Do not turn this progression into a mandatory set of headings. Adapt the structure to the topic.

### Tables and quick references

Use compact tables when they make comparisons, operation results, or differences between related concepts
easier to understand.

Prefer tables for structured comparisons and prose for causal explanations.

Do not use a table as a replacement for explaining an unfamiliar concept.

When useful, finish the lesson with a compact quick reference that summarizes important operations, rules,
or distinctions for later review and interview preparation.

Do not add a quick reference if it would simply duplicate an already concise lesson.

### Navigation

Link to `hello.go` as a runnable companion for practice.

Keep the explanations in `README.md` itself.

Link to other lessons at the point where a related concept appears, rather than collecting unrelated links
in a separate section.

Finish the lesson with an `Источники` section containing links to the relevant official documentation.

## Code Examples

### Examples in README

Place short Go code blocks near the explanation they illustrate. Each example must be independently understandable
and demonstrate one concept or a small group of closely related concepts.

By default, write statements as if they were placed directly inside `main`:

- Declare all variables, constants, and other values needed by the example within that example.
- Do not rely on declarations from previous snippets or on code in `hello.go`.
- Omit `package main`, imports, and the surrounding `main` function when they add no educational value.
- Demonstrate operations directly, using concrete values instead of unnecessary parameters or configuration.
- Do not extract simple operations into custom helper functions merely for organization or reuse.
- When the topic requires functions, types, methods, or multiple files, show the complete necessary context.
  Include a full program when declarations cannot reasonably be placed inside `main`.

Use the smallest example that clearly demonstrates the concept. Prefer several independent examples to one large
program covering unrelated concepts. Use descriptive identifiers and idiomatic Go.

Handle errors appropriately and simply. Do not let error wrapping, logging, architecture, or infrastructure dominate
the example. Never silently ignore an error that matters to the demonstrated behavior.

Show expected output using concise inline comments OR a separate fenced `text` block, not both for the same output.
For variable output, describe the expected behavior instead of inventing an exact result.
Use concise Russian comments to explain important operations, non-obvious behavior, state changes, and expected
results directly where they occur in the code.

Comments should help the reader follow the example step by step. Do not comment self-explanatory syntax or
duplicate surrounding prose. Use surrounding prose for explanations that apply beyond the example.

Clearly label examples that intentionally fail to compile or panic and explain the cause.

### Runnable examples

`hello.go` contains runnable, idiomatic Go examples in `package main` and reinforces the README in the same order.

- Prefer direct sequential code inside `main` for simple operations.
- Use separate functions or local scopes only when the topic requires them or they genuinely improve clarity.
- Avoid helper abstractions, production-oriented architecture, excessive error wrapping, and unrelated infrastructure.
- Prefer standard library solutions and minimal dependencies.
- Cover the main behaviors and genuinely important nuances discussed in the README.
- Keep examples deterministic when doing so does not substantially increase complexity.
- External services are acceptable when they naturally fit the topic. Document network access or other prerequisites
  and explain which output is not guaranteed. Do not build a mock server solely to avoid an external dependency
  when that server introduces more complexity than the operation being taught.
- Do not execute examples that intentionally fail to compile or panic. Document them in comments or in the README.

Keep the runnable example close to the teaching example. Do not make the reader learn additional mechanisms simply
to understand how the demonstration works. Educational clarity takes precedence over production code organization.

## Writing Style

Write all lesson explanations in Russian.

Use natural, direct, and technically precise language.

Use established English technical terms when they are more recognizable or accurate than their Russian
translations. Introduce their meaning when necessary.

Prefer concrete explanations over abstract formulations.

Assume the reader understands programming but needs to understand the specific rules and behavior of Go.

Do not explain fundamental programming concepts unless their behavior in Go differs in a meaningful way.

Avoid filler phrases, conversational padding, rhetorical questions, and unnecessary transitions.

Do not sacrifice technical accuracy for simplicity.

## Markdown Formatting

Limit Markdown source lines to 120 characters, including `README.md` and `AGENTS.md`.

Use consistent Markdown formatting:

- Use `#` for the lesson title.
- Use `##` for major concepts.
- Use `###` for distinct rules and subsections.
- Use fenced code blocks with the `go` language identifier for Go examples.
- Use inline code for identifiers, types, expressions, commands, and language keywords.
- Use numbered lists for sequential steps.
- Use bullet lists for independent points.
- Use tables for compact structured comparisons.

Keep each paragraph or list item focused on one point.

Avoid unnecessary nested lists, deeply nested headings, and excessive formatting.

## Official Sources

Verify technical claims against official Go sources, including claims from material provided by the user.

Use:

- [Go Language Specification](https://go.dev/ref/spec) for syntax and semantic guarantees.
- [Effective Go](https://go.dev/doc/effective_go) for established idioms and conventions.
- [Go Blog](https://go.dev/blog/) for official explanations of language concepts.
- [Standard library](https://pkg.go.dev/std) for API behavior.
- [Go release notes](https://go.dev/doc/devel/release) for version-specific changes.
- [Go FAQ](https://go.dev/doc/faq) for language design decisions and common questions.

Prefer primary sources over third-party tutorials.

Use runtime or compiler source code only when implementation-specific behavior is relevant to the lesson.

Distinguish between specification guarantees, documented API behavior, and current implementation details.

Check the installed Go version when version-specific behavior matters.

In the `Источники` section, link to the exact documentation sections, articles, or API symbols that support
the lesson.

Do not include generic documentation links when a more specific reference is available.

Do not claim that a source was verified if it could not be accessed.

## Build and Verify

Run the following commands from the repository root on the lesson branch:

| Command | Purpose |
| --- | --- |
| `gofmt -w hello.go` | Apply standard Go formatting. |
| `go run hello.go` | Compile and run the lesson. |
| `go build hello.go` | Verify that the lesson builds successfully. |
| `go vet hello.go` | Check the example for common mistakes. |

Compare actual program output with the expected output or behavior documented in `hello.go` and `README.md`.
Verify independent README snippets in a minimal program when needed; do not add scaffolding to the README solely
for verification. Correct discrepancies before completing the lesson. If external prerequisites are unavailable,
report the limitation instead of claiming the example ran or adding unrelated infrastructure.

The generated executables are ignored by Git.

For a multi-file example, also verify the documented command that includes all required files.

If the lesson has a `go.mod`, also verify:

- `go run .`
- `go build .`
- `go vet ./...`

There is no coverage target.

If a single-file lesson without a module needs regression tests, use `hello_test.go` and run
`go test hello.go hello_test.go`.

For a lesson with a module, run `go test ./...`.

Name tests `TestSomething` and use Go's `testing` package.

## Lesson Quality Checklist

Before completing a lesson, review it from the perspective of a developer learning the topic for the first time.

Verify that:

- The main concept, purpose, and ordinary usage are clear on the first reading.
- Necessary mechanisms are explained well enough to predict behavior, not just memorize syntax.
- The depth matches the supplied material unless a clear educational reason justifies additional detail.
- Essential Go-specific nuances and realistic mistakes are not omitted and are visibly highlighted when appropriate.
- Secondary details do not interrupt or obscure the main explanation.
- Every README example is independent, contains the necessary declarations, and is understandable on its own.
- Simple operations are demonstrated directly, without unnecessary helper functions or infrastructure.
- `hello.go` reinforces the lesson without adding unrelated complexity.
- Technical claims and expected outputs are correct; external prerequisites and variable output are identified.
- The README stands on its own and is easy to scan for later interview preparation.
- No unnecessary explanations, duplicated output, or filler remain.

Use compact tables, short lists, bold emphasis, or simple text diagrams when they genuinely improve understanding.
Do not use decorative formatting or mandatory summaries. Place warnings near the relevant code.

A lesson is complete when the reader understands the topic and its important nuances, not when every related
fact has been covered. Revise the lesson if the main idea is obscured or an essential explanation is missing.

## Commits and Pull Requests

Write short commit subjects in Russian, for example:

- `Добавить урок 012 о функциях и параметрах`
- `Уточнить именованные результаты в уроке 012`

In pull requests, name the lesson, summarize the changes, list the performed checks, and link a related issue
if one exists.

Report any checks that could not be performed and explain why.
