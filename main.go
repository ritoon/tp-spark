package main

import (
	"fmt"

	"tp-spark/calcul"

	"github.com/sirupsen/logrus"
)

func main() {
	result := calcul.Add(2, 3)

	fmt.Println(result)

	logrus.WithFields(logrus.Fields{
		"animal": "walrus",
	}).Info("A walrus appears")

	resultSub := calcul.Sub(5, 2)
	fmt.Println(resultSub)

	var u User
	u.FirstName = "Chuck"
	u.LastName = "Norris"
	u.Age = 73
	u.Country = "USA"
	fmt.Println(u.FullName("boujour!"))

	fmt.Println(FullName(u, "boujour!"))

	var a Animal
	a.Name = "Winnie"
	a.Species = "Bear"
	a.Age = 10
	fmt.Println(a.FullName())

	err := CreateError()
	if err != nil {
		fmt.Println(err)
		return
	}
}

type User struct {
	FirstName string
	LastName  string
	Age       int
	Country   string
}

func (u *User) FullName(str string) string {
	return u.FirstName + " " + u.LastName + " " + str
}

func FullName(u User, str string) string {
	return u.FirstName + " " + u.LastName + " " + str
}

type Animal struct {
	Name    string
	Species string
	Age     int
}

func (a *Animal) FullName() string {
	return a.Name + " " + a.Species + " " + fmt.Sprint(a.Age)
}

type Toto int

func (t *Toto) FullName() string {
	return fmt.Sprint(*t)
}
