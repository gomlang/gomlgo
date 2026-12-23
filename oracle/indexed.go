package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
)

type factType struct {
	*normalizedType
	Reference int `json:"type_ref,omitempty"`
}

type typeTable struct {
	indices map[string]*factType
	entries []json.RawMessage
}

func (table *typeTable) intern(value *normalizedType) *factType {
	if table == nil {
		return &factType{normalizedType: value}
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return &factType{normalizedType: value}
	}
	if existing := table.indices[string(encoded)]; existing != nil {
		return existing
	}
	table.entries = append(table.entries, encoded)
	entry := &factType{}
	table.indices[string(encoded)] = entry
	return entry
}

func (table *typeTable) numberEntries() {
	slices.SortFunc(table.entries, func(left, right json.RawMessage) int { return bytes.Compare(left, right) })
	for index, encoded := range table.entries {
		table.indices[string(encoded)].Reference = index + 1
	}
}

type factBatch struct {
	Section string `json:"section"`
	Final   bool   `json:"final"`
	Rows    any    `json:"rows"`
}

func writeIndexedCheck(encoder *json.Encoder, source []byte) error {
	table := &typeTable{indices: map[string]*factType{}, entries: []json.RawMessage{}}
	response := checkPackage(source, table)
	table.numberEntries()
	header := emptyTypeCheckResponse()
	header.Mode = "type-check-indexed"
	header.OK = response.OK
	header.Package = response.Package
	header.Diagnostics = response.Diagnostics
	if err := encoder.Encode(header); err != nil {
		return err
	}
	if err := encoder.Encode(table.entries); err != nil {
		return err
	}
	sections := []struct {
		name string
		rows any
	}{
		{"package_scope", response.PackageScope},
		{"types", response.Types},
		{"defs", response.Defs},
		{"uses", response.Uses},
		{"implicits", response.Implicits},
		{"selections", response.Selections},
		{"scopes", response.Scopes},
		{"instances", response.Instances},
		{"init_order", response.InitOrder},
		{"file_versions", response.FileVersions},
		{"universe_scope", response.UniverseScope},
		{"unsafe_scope", response.UnsafeScope},
	}
	for _, section := range sections {
		rows := reflect.ValueOf(section.rows)
		for {
			count := min(rows.Len(), 2048)
			batch := factBatch{Section: section.name, Final: count == rows.Len(), Rows: rows.Slice(0, count).Interface()}
			if err := encoder.Encode(batch); err != nil {
				return err
			}
			if batch.Final {
				break
			}
			rows = rows.Slice(count, rows.Len())
		}
	}
	return nil
}
