package links

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Unknown is a number in a page that looks like a record's and is in no table of this package.
type Unknown struct{ Fields []string }

func (u *Unknown) Error() string {
	return "links: say in links/kinds.go what these fields count: " + strings.Join(u.Fields, ", ")
}

// frame is one open object or list while reading a page.
type frame struct {
	list bool
	// name is the field being read, when it is an object.
	name string
	key  bool
}

// JSON seals the numbers of records in a page's props or another answer for the site's own pages. page is the name of the
// component, or the route of an answer without one. Everything else keeps its bytes. A field that looks like the number
// of a record and is in no table stays as it is, and comes back as an *Unknown error next to the sealed body.
func (s *Sealer) JSON(page string, body []byte) ([]byte, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(body), jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	out := make([]byte, 0, len(body)+len(body)/8)
	written := 0
	replace := func(raw int, text string) {
		end := int(dec.InputOffset())
		out = append(append(out, body[written:end-raw]...), '"')
		out = append(append(out, text...), '"')
		written = end
	}

	var stack []frame
	var unknown []string
	for {
		kind := dec.PeekKind()
		top := len(stack) - 1
		isKey := kind == '"' && top >= 0 && !stack[top].list && !stack[top].key
		if kind == '0' || kind == '"' {
			value, err := dec.ReadValue()
			if err != nil {
				return nil, err
			}
			switch {
			case isKey:
				name, err := strconv.Unquote(string(value))
				if err != nil {
					name = string(value)
				}
				if digits(name) {
					if k, ok := mapKind(page, stack); ok && k != "" {
						if id, err := strconv.ParseInt(name, 10, 64); err == nil {
							replace(len(value), s.Seal(k, id))
						}
					} else if !ok {
						unknown = append(unknown, page+":"+path(stack, false)+"{}")
					}
				}
				stack[top].name, stack[top].key = name, true
				continue
			case kind == '0' && top >= 0:
				if k, ok := numberKind(page, stack); ok && k != "" {
					if id, err := strconv.ParseInt(string(value), 10, 64); err == nil {
						replace(len(value), s.Seal(k, id))
					}
				} else if !ok {
					unknown = append(unknown, page+":"+path(stack, true))
				}
			case kind == '"' && top > 0 && len(value) > 2 && value[1] == '/' && address(field(stack)):
				if text, err := strconv.Unquote(string(value)); err == nil {
					if sealed := s.Path(text); sealed != text {
						raw, err := jsontext.AppendQuote(nil, sealed)
						if err != nil {
							return nil, err
						}
						replace(len(value), string(raw[1:len(raw)-1]))
					}
				}
			}
			after(stack)
			continue
		}

		token, err := dec.ReadToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch token.Kind() {
		case '{', '[':
			stack = append(stack, frame{list: token.Kind() == '['})
		case '}', ']':
			stack = stack[:top]
			after(stack)
		default:
			after(stack)
		}
	}
	out = append(out, body[written:]...)
	if len(unknown) > 0 {
		slices.Sort(unknown)

		return out, &Unknown{Fields: slices.Compact(unknown)}
	}

	return out, nil
}

// after notes that the value of the field being read is over.
func after(stack []frame) {
	if len(stack) > 0 {
		stack[len(stack)-1].key = false
	}
}

// field is the nearest named field, also for a value in a list of it.
func field(stack []frame) string {
	for i := len(stack) - 1; i >= 0; i-- {
		if !stack[i].list {
			return stack[i].name
		}
	}

	return ""
}

// path is where the value being read is, such as groups/data/id. self leaves out the field that is being read.
func path(stack []frame, self bool) string {
	var names []string
	for i, f := range stack {
		if !f.list && (self || i < len(stack)-1) && !digits(f.name) && f.name != "props" {
			names = append(names, f.name)
		}
	}

	return strings.Join(names, "/")
}

// numberKind is what the number being read counts. ok is false for one that looks like a record's and is in no table.
func numberKind(page string, stack []frame) (kind Kind, ok bool) {
	at := path(stack, true)
	if kind, ok := lookup(page, at); ok {
		return kind, true
	}
	name := field(stack)
	if strings.HasSuffix(name, "_by") {
		return "User", true
	}
	if !idField(name) {
		return "", true
	}
	if name != "id" && name != "ids" {
		kind, ok = fields[strings.TrimSuffix(strings.TrimSuffix(name, "s"), "_id")]

		return kind, ok
	}
	names := strings.Split(at, "/")
	for i := len(names) - 2; i >= 0; i-- {
		if names[i] != "data" {
			if kind, ok = fields[names[i]]; !ok {
				kind, ok = fields[strings.TrimSuffix(names[i], "s")]
			}

			return kind, ok
		}
	}

	return "", false
}

// mapKind is what the keys of the object being read count.
func mapKind(page string, stack []frame) (Kind, bool) {
	return lookup(page, path(stack, false)+"{}")
}

// lookup finds the most exact entry of fieldsOf for a field: its page and whole path, or else the longest end of the path.
func lookup(page, at string) (Kind, bool) {
	if kind, ok := fieldsOf[page+":"+at]; ok {
		return kind, true
	}
	if strings.HasPrefix(page+":"+at, asWritten) {
		return "", true
	}
	for {
		if kind, ok := fieldsOf[at]; ok {
			return kind, true
		}
		_, rest, more := strings.Cut(at, "/")
		if !more {
			return "", false
		}
		at = rest
	}
}
