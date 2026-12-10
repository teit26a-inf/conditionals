package exercises

import "fmt"

func ExampleTemperatureLabel() {
	fmt.Println(TemperatureLabel(-1))
	fmt.Println(TemperatureLabel(0))
	fmt.Println(TemperatureLabel(19))
	fmt.Println(TemperatureLabel(20))

	// Output:
	// freezing
	// cold
	// cold
	// warm
}
