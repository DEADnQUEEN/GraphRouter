package utils

type Comparable interface {
	GetObjectWeight() float64
	ToString() string
	GetUnique() int
}
