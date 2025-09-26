package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	fmt.Println("Hola world")

	i := func() int {
		var a = "initial"
		fmt.Println(a)

		var b, c int = 1, 2
		fmt.Println(b, c)

		var d = true
		fmt.Println(d)

		var e int
		fmt.Println(e)

		f := "apple"
		fmt.Println(f)

		const s string = "constant"

		j := func() {
			fmt.Println(s)

			const n = 500000000
			const d = 3e20 / n

			fmt.Println(d)
			fmt.Println(int64(d))
			fmt.Println(math.Sin(n))

			for l := 1; l <= 4; l++ {
				fmt.Println("nig", l)
			}
		}

		j()

		return 0
	}

	const s string = "consctans"

	i()

	k := func() {

		for k := 0; k < 3; k++ {
			fmt.Println(k)
		}

	}
	k()

	b := func() {
		if 8%2 == 0 {
			fmt.Println("8 - chetnoe")
		}
	}
	b()

	r := func() {
		if 7%2 == 0 {
			fmt.Println("7 - chetnoe")
		} else {
			fmt.Println("7 - Nechetnoe")
		}
	}
	r()
	u := func() {

		val := i()
		val = 3
		fmt.Print("Write ", val, " as ")
		switch val {
		case 1:
			fmt.Println("one")
		case 2:
			fmt.Println("two")
		case 3:
			fmt.Println("three")
		default:
			fmt.Println("undefined")
		}
		{
			switch time.Now().Weekday() {
			case time.Saturday, time.Sunday:
				fmt.Println("vihodnie")
			default:
				fmt.Println("rabochii denek")
			}
		}
		{
			t := time.Now()
			switch {
			case t.Hour() < 12:
				fmt.Println("do poludnya")
			default:
				fmt.Println("posle poludnya")
			}
		}

	}
	u()

	q := func() {
		var y [7]int
		fmt.Println("emp:", y)
		y[4] = 100
		fmt.Println("set:", y)
		fmt.Println("get:", y[4])
	}
	q()

}
