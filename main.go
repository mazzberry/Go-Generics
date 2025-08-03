package main

import (
	"encoding/json"
	"fmt"
	"genericList/generics"
)

type Person struct {
	Name string
	Age  uint16
	Id   int
}

func main() {
	GenericInt()
	GenericString()
	GenericStruct()
}

func GenericInt() {
	list1 := generics.List[int]{Items: []int{}}

	list1.Add(12)
	list1.Add(13)
	list1.Add(14)
	list1.Add(15)
	list1.Add(16)
	list1.Add(17)
	list1.Add(18)
	list1.Add(19)
	fmt.Printf("%v\n", list1.Items)

	list1.InsertAt(2, 5)
	fmt.Printf("%v\n", list1.Items)

	list1.RemoveAt(4)
	fmt.Printf("%v\n", list1.Items)

	fmt.Println(list1.Find(14))

	list1.Remove(17)
	fmt.Printf("%v\n", list1.Items)

}

func GenericString() {
	list2 := generics.List[string]{Items: []string{}}

	list2.Add("mohammad")
	list2.Add("ali")
	list2.Add("hosseini")
	list2.Add("hasan")
	fmt.Printf("%v\n", list2.Items)

	list2.InsertAt(2, "ahmad")
	fmt.Printf("%v\n", list2.Items)

	list2.Remove("mohammad")
	fmt.Printf("%v\n", list2.Items)
}

func GenericStruct() {
	list3 := generics.List[Person]{Items: []Person{}}

	list3.Add(Person{Name: "alireza", Age: 13, Id: 400})
	list3.Add(Person{Name: "Mohammadreza", Age: 21, Id: 310})
	list3.Add(Person{Name: "Maryam", Age: 20, Id: 311})
	list3.Add(Person{Name: "Morteza", Age: 15, Id: 312})
	fmt.Printf("%v\n", list3.Items)

	list3.Remove(Person{Name: "alireza", Age: 13, Id: 400})
	fmt.Printf("%v\n", list3.Items)

	list3.InsertAt(2, Person{Name: "Sara", Age: 2, Id: 313})
	fmt.Printf("%v\n", list3.Items)

	jdata, _ := json.Marshal(list3)
	fmt.Println(string(jdata))
}
