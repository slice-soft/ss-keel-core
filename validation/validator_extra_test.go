package validation

import (
	"regexp"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidate_UsesJSONNamesAndNestedPaths(t *testing.T) {
	type core struct {
		FirstName string `json:"first_name" validate:"required"`
	}
	type dto struct {
		Email string `json:"email" validate:"required,email"`
		Core  core   `json:"core"`
	}
	errs := Validate(dto{Email: "x"})
	got := map[string]string{}
	for _, e := range errs {
		got[e.Field] = e.Message
	}
	if got["email"] != "must be a valid email" || got["core.first_name"] != "this field is required" {
		t.Fatalf("unexpected errors: %+v", errs)
	}
}

func TestValidate_NonStructIsNotAPanic(t *testing.T) {
	items := []struct {
		Name string `validate:"required"`
	}{{}}
	if errs := Validate(&items); errs != nil {
		t.Fatalf("expected nil for a slice, got %v", errs)
	}
}

func TestHumanMessage_NumbersCollectionsAndOneOf(t *testing.T) {
	type dto struct {
		Year  int      `json:"year" validate:"min=2000"`
		Tags  []string `json:"tags" validate:"min=1"`
		Role  string   `json:"role" validate:"oneof=ADMIN EDITOR"`
		Score int      `json:"score" validate:"lte=10"`
	}
	got := map[string]string{}
	for _, e := range Validate(dto{Year: 1999, Role: "X", Score: 11}) {
		got[e.Field] = e.Message
	}
	want := map[string]string{
		"year":  "must be at least 2000",
		"tags":  "minimum 1 items",
		"role":  "must be one of: ADMIN, EDITOR",
		"score": "must be at most 10",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}
}

func TestRegisterValidation(t *testing.T) {
	slug := regexp.MustCompile(`^[a-z0-9_]+$`)
	err := RegisterValidation("snake", func(fl validator.FieldLevel) bool {
		return slug.MatchString(fl.Field().String())
	}, "only lowercase letters, digits and _")
	if err != nil {
		t.Fatal(err)
	}
	type dto struct {
		Key string `json:"key" validate:"snake"`
	}
	errs := Validate(dto{Key: "Bad Key"})
	if len(errs) != 1 || errs[0].Field != "key" || errs[0].Message != "only lowercase letters, digits and _" {
		t.Fatalf("unexpected: %+v", errs)
	}
	if errs := Validate(dto{Key: "good_key"}); errs != nil {
		t.Fatalf("unexpected: %+v", errs)
	}
}
