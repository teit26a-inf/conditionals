package examples

import "fmt"

func ExampleFreezingWarning() {
	FreezingWarning(-1)
	FreezingWarning(0)
	FreezingWarning(20)

	// Output:
	// warning: freezing
}

func ExampleWaterState() {
	fmt.Println(WaterState(-1))
	fmt.Println(WaterState(0))
	fmt.Println(WaterState(99))
	fmt.Println(WaterState(100))

	// Output:
	// solid
	// solid
	// liquid
	// gas
}

func ExampleIsComfortable() {
	fmt.Println(IsComfortable(17))
	fmt.Println(IsComfortable(18))
	fmt.Println(IsComfortable(24))
	fmt.Println(IsComfortable(25))

	// Output:
	// false
	// true
	// true
	// false
}
