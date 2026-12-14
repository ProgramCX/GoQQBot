# Accessibility

We want developers to be able to read the GoQQBot guides, run the examples, and report problems using their preferred tools.

## Documentation and examples

The [documentation website](https://programcx.github.io/GoQQBot/) uses VitePress. The same guides are available as [Markdown files](wiki/README.md) for use in a browser or local editor. The [Go examples](examples/) are available as source files.

When editing documentation, use a logical heading order, descriptive links, table headers, and meaningful alternative text for images. Include commands and error messages as selectable text. Check that navigation works with a keyboard and that text stays readable when zoomed.

## Bot messages

Give buttons descriptive labels and explain important actions in text. Avoid relying on color, emoji, or an image alone to communicate a result. QQ clients may render the same message differently. When testing a change, check the affected client and include its version in your report.

## Report a barrier

Use the [documentation issue form](https://github.com/ProgramCX/GoQQBot/issues/new?template=documentation.yml) and select **Accessibility**. Include the page or example, what you were trying to do, and where you got stuck. Browser, operating system, QQ client, and assistive technology details can help reproduce the issue.

If the form itself is difficult to use, email [programcx@outlook.com](mailto:programcx@outlook.com). A text description is enough.
