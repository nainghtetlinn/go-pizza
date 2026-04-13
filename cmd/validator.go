package main

import (
	"slices"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/nainghtetlinn/go-pizza/internal/models"
)

func RegisterCustomValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("valid_pizza_type", createSliceValidator(models.PizzaTypes))
		v.RegisterValidation("valid_pizza_size", createSliceValidator(models.PizzaSizes))
	}
}

func createSliceValidator(validValues []string) validator.Func {
	return func(fl validator.FieldLevel) bool {
		return slices.Contains(validValues, fl.Field().String())
	}
}
