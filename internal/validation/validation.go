package validation

import (
	"regexp"

	"github.com/go-playground/validator/v10"
	"github.com/nevinmanoj/bhavana-backend/internal/core"
	"github.com/nevinmanoj/bhavana-backend/internal/rbac"
)

var mobileRe = regexp.MustCompile(`^[6-9][0-9]{9}$`)

func NewValidator()*validator.Validate {
	v := validator.New()

	// register event status validation
	v.RegisterValidation("event_status", func(fl validator.FieldLevel) bool {
		status, ok := fl.Field().Interface().(core.EventStatus)
		if !ok {
			return false
		}
		return status.IsValid()
	})

	//register user role validation
	v.RegisterValidation("user_role", func(fl validator.FieldLevel) bool {
		role, ok := fl.Field().Interface().(rbac.UserRole)
		if !ok {
			return false
		}
		return role.IsValid()
	})

	//register category validation
	v.RegisterValidation("category", func(fl validator.FieldLevel) bool {
		category, ok := fl.Field().Interface().(core.Category)
		if !ok {
			return false
		}
		return category.IsValid()
	})

	//register event category validation (also allows the event-only COMMON)
	v.RegisterValidation("event_category", func(fl validator.FieldLevel) bool {
		category, ok := fl.Field().Interface().(core.Category)
		if !ok {
			return false
		}
		return category.IsValidForEvent()
	})

	//register event age group validation
	v.RegisterValidation("age_group", func(fl validator.FieldLevel) bool {
		ageGroup, ok := fl.Field().Interface().(core.AgeGroup)
		if !ok {
			return false
		}
		return ageGroup.IsValid()
	})

	//register event scoring mode validation
	v.RegisterValidation("scoring_mode", func(fl validator.FieldLevel) bool {
		mode, ok := fl.Field().Interface().(core.ScoringMode)
		if !ok {
			return false
		}
		return mode.IsValid()
	})

	//register school status validation
	v.RegisterValidation("school_status", func(fl validator.FieldLevel) bool {
		status, ok := fl.Field().Interface().(core.SchoolStatus)
		if !ok {
			return false
		}
		return status.IsValid()
	})

	//register mobile validation (10-digit Indian mobile, already normalized)
	v.RegisterValidation("mobile", func(fl validator.FieldLevel) bool {
		return mobileRe.MatchString(fl.Field().String())
	})

	return v
}
