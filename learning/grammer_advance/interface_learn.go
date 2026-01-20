package grammer_advance

import "fmt"

// 接口仅仅是一组规范，并没有具体实现
type Person interface{
	Say(string) string
	Walk(int)
}

type Man interface {
	Exercise()
	Person
}

type Number int 

func (n Number) Say(s string) string {
	return "bibibiibibib"
}

func (n Number) Walk(step int) {
	fmt.Println("can not walk")
}


