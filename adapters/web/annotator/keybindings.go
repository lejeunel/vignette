package annotator

import (
	. "maragu.dev/gomponents"
)

type KeyBinding struct {
	Key    string
	Action AnnotatorAction
}

type KeyBinder struct {
	bindings []KeyBinding
}

func (kb *KeyBinder) AddKeyBinding(key string, action AnnotatorAction) {
	kb.bindings = append(kb.bindings, KeyBinding{Key: key, Action: action})
}

func (kb *KeyBinder) Build() Node {
	out := []Node{Attr("x-data")}
	for _, kb := range kb.bindings {
		out = append(out,
			Attr("@keydown."+kb.Key+".window", `
		if ($event.ctrlKey || $event.metaKey || $event.altKey) return;
		if ($event.target.closest('input, textarea, select, [contenteditable]')) return;
		if (Annotation.LabelPicker.isOpen()) return;
		$event.preventDefault();
		`+kb.Action.String()),
		)
	}
	return Group(out)
}

func MakeDefaultKeyBinder() KeyBinder {
	kb := KeyBinder{}
	kb.AddKeyBinding("l", AddImageLabelAction)
	return kb
}
