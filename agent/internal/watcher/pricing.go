package watcher

// spotDiscount is the multiplier applied to on-demand prices for spot instances.
const spotDiscount = 0.3

// GPUInstancePricing maps instance type names to their on-demand hourly cost
// in USD. These are approximate AWS list prices and are used as a fallback when
// real-time pricing is unavailable.
var GPUInstancePricing = map[string]float64{
	// P3 — NVIDIA V100
	"p3.2xlarge":  3.06,
	"p3.8xlarge":  12.24,
	"p3.16xlarge": 24.48,

	// P4d — NVIDIA A100 40 GB
	"p4d.24xlarge": 32.77,

	// P5 — NVIDIA H100
	"p5.48xlarge": 98.32,

	// G4dn — NVIDIA T4
	"g4dn.xlarge":   0.526,
	"g4dn.2xlarge":  0.752,
	"g4dn.4xlarge":  1.204,
	"g4dn.8xlarge":  2.176,
	"g4dn.12xlarge": 3.912,
	"g4dn.16xlarge": 4.352,
	"g4dn.metal":    7.824,

	// G5 — NVIDIA A10G
	"g5.xlarge":   1.006,
	"g5.2xlarge":  1.212,
	"g5.4xlarge":  1.624,
	"g5.8xlarge":  2.448,
	"g5.12xlarge": 5.672,
	"g5.16xlarge": 4.096,
	"g5.24xlarge": 8.144,
	"g5.48xlarge": 16.288,
}

// GetHourlyCost returns the estimated hourly cost in USD for the given instance
// type. If isSpot is true the on-demand price is multiplied by 0.3 to
// approximate spot pricing. Returns 0 if the instance type is unknown.
func GetHourlyCost(instanceType string, isSpot bool) float64 {
	price, ok := GPUInstancePricing[instanceType]
	if !ok {
		return 0
	}
	if isSpot {
		return price * spotDiscount
	}
	return price
}
