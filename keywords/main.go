package main

import (
	"fmt"
	"strconv"
	"time"
)

type printer interface {
	Print() string
}

type StringPrinter struct {
	Text string
}

func (p *StringPrinter) Print() string {
	return p.Text
}

type IntPrinter struct {
	Value int
}

func (p *IntPrinter) Print() string {
	return strconv.Itoa(p.Value)
}

func main() {
	defer fmt.Println("That's all folks!")

	const max = 50

	for i := 1; i < max; i++ {
		go DoSomething(i)
	}

	var collection []any = []any{"Hello", 42, 3.14, true}
	for _, v := range collection {
		fmt.Printf("%T 	%v\n", v, v)
	}

	time.Sleep(3 * time.Second)
}

func DoSomething(i int) {
	var w printer
	switch {
	case i%15 == 0:
		w = &StringPrinter{Text: "FizzBuzz"}
	case i%3 == 0:
		w = &StringPrinter{Text: "Fizz"}
	case i%5 == 0:
		w = &StringPrinter{Text: "Buzz"}
	default:
		w = &IntPrinter{Value: i}
	}
	fmt.Printf("%T 	%s\n", w, w.Print())
}
