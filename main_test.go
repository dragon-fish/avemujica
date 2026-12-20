package main

import (
	"strings"
	"testing"
)

func TestBindings(t *testing.T) {
	code, err := compile(`package example
func view(){
 // <Skip />
 <For each={items} key={key} item={id string}>
  <controls.Key onClick={func(){ log("}", id) }}>
   <Text>{label(id)}</Text>
  </controls.Key>
 </For>
}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"ui.For(items, key, func(id string)", "controls.Key(controls.KeyProps{OnClick:", "ui.Text(func() string { return label(id) })"} {
		if !strings.Contains(string(code), fragment) {
			t.Errorf("missing %q in %s", fragment, code)
		}
	}
}

func TestMalformedMarkup(t *testing.T) {
	for _, tree := range []string{"<Row></Box>", "<Box gap={1} gap={2} />", "<For each={xs} key={k} item={i}></For>", "<Text>{broken(}</Text>"} {
		if _, err := compile("package example\nfunc view(){\n" + tree + "\n}"); err == nil {
			t.Errorf("accepted %s", tree)
		}
	}
}
