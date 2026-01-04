package utils

type BaseInstance interface {
	String() string
}

type Comparable interface {
	BaseInstance
	GetObjectWeight() float64
	ToString() string
	GetUnique() int
}

type CustomStruct[T any] interface {
	Count() int
	ForEach(func(item T) bool)
	ShowAll()
}
