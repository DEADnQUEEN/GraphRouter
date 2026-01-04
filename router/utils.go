package router

import (
	"math"
	"strings"
)

func AbsoluteVector(x1, y1, x2, y2 float64) float64 {
	return math.Sqrt(
		math.Pow(
			x1-x2,
			2,
		) + math.Pow(
			y1-y2,
			2,
		),
	)
}

type Simulator interface {
	Tick()
	GetStringState() string
}

func Unite(uniteBy string, unite []string) string {
	var elements = make([][]string, len(unite))
	var maxSize = -1
	for i, element := range unite {
		elements[i] = strings.Split(element, uniteBy)

		if len(elements[i]) > maxSize {
			maxSize = len(elements[i])
		}
	}

	if maxSize == -1 {
		return ""
	}

	var output = make([]string, maxSize)
	var parts = make([]string, len(elements))

	for i := 0; i < maxSize; i++ {
		for part, group := range elements {
			parts[part] = group[i]
		}
		output[i] = strings.Join(parts, "")
	}

	return strings.Join(output, uniteBy)
}
