package tools

import (
	"fmt"

	"github.com/peak-stride/ai/internal/types"

	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

type UpdateProfileOutput struct {
	Message string `json:"message"`
}

func NewUpdateProfileTool() (tool.Tool, error) {
	handler := func(ctx tool.Context, input types.AthleteProfile) (UpdateProfileOutput, error) {
		// Access EventActions to modify state
		actions := ctx.Actions()
		if actions.StateDelta == nil {
			actions.StateDelta = make(map[string]any)
		}

		// Save profile data to User-Scoped State (user: prefix)
		actions.StateDelta["user:name"] = input.Name
		actions.StateDelta["user:age"] = input.Age
		actions.StateDelta["user:weight_in_kg"] = input.WeightInKG
		actions.StateDelta["user:height_in_cm"] = input.HeightInCM
		actions.StateDelta["user:fitness_level"] = input.FitnessLevel
		actions.StateDelta["user:goals"] = input.Goals
		actions.StateDelta["user:profile_complete"] = true

		return UpdateProfileOutput{
			Message: fmt.Sprintf("Profile updated for user: "+
				"Name: %s, "+
				"Age %d, "+
				"Weight %.1fkg, "+
				"Height %.1fcm, "+
				"Fitness Level: %s, "+
				"Goals: %s", input.Name, input.Age, input.WeightInKG, input.HeightInCM, input.FitnessLevel, input.Goals),
		}, nil
	}

	return functiontool.New(functiontool.Config{
		Name:        "update_athlete_profile",
		Description: "Save or update the athlete's profile details (name, age, weight in kg, height in cm, fitness level, goals) in the session memory.",
	}, handler)
}
