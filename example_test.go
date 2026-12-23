package errpath_test

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/MarkRosemaker/errpath"
)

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

// Each function names only its own step and wraps the error it got.
func Example() {
	err := ValidatePets(map[string]Pet{
		"bird": {Name: "Tweety"},
		"cat":  {Name: "Tom", Tags: []string{"grey", "very cute"}},
		"dog":  {},
	})
	fmt.Println(err)

	_, missing := errors.AsType[*errpath.ErrRequired](err)
	fmt.Println(missing)
	// Output:
	// pets["cat"].tags[1] ("very cute") is invalid: contains a space
	// pets["dog"].name is required
	// true
}

func ExampleErrInvalid() {
	fmt.Println(&errpath.ErrField{Field: "status", Err: &errpath.ErrInvalid[string]{
		Value: "lost", Enum: []string{"available", "sold"},
	}})
	// Output: status ("lost") is invalid, must be one of: "available", "sold"
}
