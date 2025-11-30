package types

type AthleteProfile struct {
	Name         string  `json:"name"`
	Age          int     `json:"age"`
	WeightInKG   float64 `json:"weight_in_kg"`
	HeightInCM   float64 `json:"height_in_cm"`
	FitnessLevel string  `json:"fitness_level"`
	Goals        string  `json:"goals"`
}
