package examples

import "fmt"

func ExamplePrintIfPositive() {
	PrintIfPositive(3)
	PrintIfPositive(0)
	PrintIfPositive(-1)

	// Output:
	// 3
}

func ExampleEvenOrOdd1() {
	fmt.Println(EvenOrOdd1(4))
	fmt.Println(EvenOrOdd1(5))

	// Output:
	// even
	// odd
}

func ExampleEvenOrOdd2() {
	fmt.Println(EvenOrOdd2(4))
	fmt.Println(EvenOrOdd2(5))

	// Output:
	// even
	// odd
}

func ExampleSignLabel1() {
	fmt.Println(SignLabel1(-1))
	fmt.Println(SignLabel1(0))
	fmt.Println(SignLabel1(1))

	// Output:
	// negative
	// zero
	// positive
}

func ExampleSignLabel2() {
	fmt.Println(SignLabel2(-1))
	fmt.Println(SignLabel2(0))
	fmt.Println(SignLabel2(1))

	// Output:
	// negative
	// zero
	// positive
}

func ExampleIsSingleDigit() {
	fmt.Println(IsSingleDigit(-1))
	fmt.Println(IsSingleDigit(0))
	fmt.Println(IsSingleDigit(9))
	fmt.Println(IsSingleDigit(10))

	// Output:
	// false
	// true
	// true
	// false
}
