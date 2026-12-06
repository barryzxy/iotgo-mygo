package flow

import (
	"encoding/json"
	"fmt"
)

// DocSchemaVersion is the shape of a screen file this package reads and
// writes. It is written in the envelope rather than on the Doc itself: a
// screen built in code says nothing about which file it would go into, and
// a Doc that came back from a file
// has to compare equal to the one that
// went in.
const DocSchemaVersion = 1

// docFile is a screen as it sits in a file.
type docFile struct {
	SchemaVersion int  `json:"schemaVersion"`
	Doc           *Doc `json:"doc"`
}

// LoadDoc reads a screen out of the JSON its file holds. What it returns has
// been through Validate: a screen whose link ends at a node that is not
// there is worth refusing at the door rather than drawing half of it.
func LoadDoc(data []byte) (*Doc, error) {
	var f docFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("flow: %w", err)
	}
	if f.SchemaVersion != DocSchemaVersion {
		return nil, fmt.Errorf("flow: screen is schema %d, this reads %d", f.SchemaVersion, DocSchemaVersion)
	}
	if f.Doc == nil {
		return nil, fmt.Errorf("flow: screen file has no screen in it")
	}
	if err := f.Doc.Validate(); err != nil {
		return nil, err
	}
	return f.Doc, nil
}

// JSON is the screen as its file would hold it. Writing one out and reading
// it back gives the same screen, including the pointer a lead's place on the
// canvas is and the path data a symbol is drawn from.
func (d *Doc) JSON() ([]byte, error) {
	if d == nil {
		return nil, fmt.Errorf("flow: no screen to write")
	}
	b, err := json.MarshalIndent(docFile{SchemaVersion: DocSchemaVersion, Doc: d}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
