# Ave Mujica 🎭

JSX-style markup for [MyGo](https://github.com/egoist/mygo) native UI, compiled to ordinary Go.

We built a drum machine and wanted to see its layout without counting nested `.Children(func() { … })` calls. This little experiment turns tags in a `.gox` file into calls to MyGo's public `ui` API. Go handles type checking. MyGo handles reactivity, layout and rendering. The generator uses only the Go standard library.

**Early community prototype.** The syntax is open for discussion. [PRs and examples are welcome](#join-in).

## Try it

Use Go 1.27.3 or later and a desktop with [MyGo's platform dependencies](https://mygo.run/docs/getting-started). Generated files are checked in so you can run both demos right away.

```sh
git clone https://github.com/dragon-fish/avemujica.git
cd avemujica
go run ./examples/counter
go run ./examples/soundcheck
```

Click pads to edit the five tracks. Press Space to start or stop the loop. Try Shuffle and adjust the tempo while it plays.

![Soundcheck with five tracks and sixteen steps](examples/soundcheck/soundcheck.png)

[Drum machine source](examples/soundcheck/main.gox) · [Reusable controls](examples/soundcheck/controls/key.gox) · [Generated Go](examples/soundcheck/main.gen.go)

After editing a source file, run the generator on that file. It overwrites the adjacent `*.gen.go`. Run the app again to see the result.

```sh
go run . examples/counter/main.gox
go run . examples/soundcheck/controls/key.gox
go run . examples/soundcheck/main.gox
```

## A counter, before and after

From [main.gox](examples/counter/main.gox):

```jsx
func counter() {
    count := ui.NewSignal(0)
    increment := func() { count.Set(count.Get() + 1) }

    <Column gap={16}>
        <Text>{strconv.Itoa(count.Get())}</Text>
        <Button onClick={increment}>Add one</Button>
    </Column>
}
```

The tags become this block in [main.gen.go](examples/counter/main.gen.go):

```go
ui.Column().Style(s.Gap(16)).Children(func() {
    ui.Text(func() string { return strconv.Itoa(count.Get()) })
    ui.Button("Add one").OnClick(increment)
})
```

MyGo runs the view once. Reading `count.Get()` inside the generated getter lets the label update on each click.

## Components

Use ordinary Go imports. A self-closing `<Beats />` calls `Beats()`. Named attributes become fields of a struct named after the function with a `Props` suffix. Paired tags pass the children as a final `func()` argument.

```jsx
<controls.Key width={100} color={accent} onClick={toggle}>
    <Text>{playLabel()}</Text>
</controls.Key>
```

```go
controls.Key(controls.KeyProps{Width: 100, Color: accent, OnClick: toggle}, func() {
    ui.Text(func() string { return playLabel() })
})
```

The function decides where to call `children()`. Without attributes the props argument is omitted. Custom props are ordinary Go values evaluated at mount. Pass a signal or a getter for live data.

## Keyed lists

```jsx
items := ui.NewSignalFunc([]string{"A", "B"}, nil)
key := func(id string) string { return id }

<For each={items} key={key} item={id string}>
    <Text>{id}</Text>
</For>
```

This calls `ui.For(items, key, func(id string) { … })`. Supply a slice, a list signal or a getter such as `items.Get`. Use stable, unique keys. Unchanged rows keep their local state across moves. MyGo can rebuild a row when its value changes under the same key.

## Limits

- Start each outer tag on a fresh line in statement position. Keep ordinary Go control flow outside the markup. Inside containers, use tags or braced calls like `{pads(r, tint)}`.
- Built-ins are `Column`, `Row`, `Box`, `Text`, `Button` and `For`. Import MyGo UI as `ui` and its style package as `s` when using `gap`.
- Use `{Go expressions}` for attributes. Native elements accept `gap`, `style` and `onClick`. Use MyGo's `s.Dynamic` for reactive styles.
- Text and button labels take trimmed literal text or one string expression. No mixed content, JSX fragments, or markup inside Go expressions.
- No editor integration or source maps yet. Go compiler diagnostics point at the generated file.

## Join in

This started in [MyGo #4178](https://github.com/egoist/mygo/issues/4178). We have limited time to maintain it alone. If you'd use it, star the repo or share a layout in [Issues](https://github.com/dragon-fish/avemujica/issues). Small PRs are very welcome, especially examples of awkward layouts, parser edge cases, and better diagnostics. Please include a small input and the Go output you expect when proposing syntax.

[MIT](LICENSE)
