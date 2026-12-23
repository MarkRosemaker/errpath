```bash
go get github.com/MarkRosemaker/errpath
```

Each function names only its own step and wraps the error it got:

```go
type Pet struct {
	Name string
	Tags []string
}

func (p Pet) Validate() error {
	if p.Name == "" {
		return &errpath.ErrField{Field: "name", Err: &errpath.ErrRequired{}}
	}

	for i, tag := range p.Tags {
		if strings.Contains(tag, " ") {
			return &errpath.ErrField{Field: "tags", Err: &errpath.ErrIndex{
				Index: i, Err: &errpath.ErrInvalid[string]{Value: tag, Message: "contains a space"},
			}}
		}
	}

	return nil
}

func ValidatePets(pets map[string]Pet) error {
	var errs []error

	for _, id := range slices.Sorted(maps.Keys(pets)) {
		if err := pets[id].Validate(); err != nil {
			errs = append(errs, &errpath.ErrKey{Key: id, Err: err})
		}
	}

	if len(errs) == 0 {
		return nil
	}

	return &errpath.ErrField{Field: "pets", Err: errors.Join(errs...)}
}
```

Errors joined with `errors.Join` get a line each, with the whole path:

```
pets["cat"].tags[1] ("very cute") is invalid: contains a space
pets["dog"].name is required
```

Every step unwraps to the next, so `errors.As` and `errors.AsType` find what is wrong at the end:

```go
_, missing := errors.AsType[*errpath.ErrRequired](err)
```
