package vectorization

import (
	"fmt"
	"math"
)

// CosineSimilarity возвращает косинусное сходство двух векторов.
// Значение 1 означает одинаковое направление, 0 — ортогональность,
// -1 — противоположное направление.
func CosineSimilarity(left, right []float32) (float64, error) {
	if len(left) == 0 || len(right) == 0 {
		return 0, fmt.Errorf("вектор не может быть пустым")
	}
	if len(left) != len(right) {
		return 0, fmt.Errorf(
			"размерности векторов не совпадают: %d и %d",
			len(left), len(right),
		)
	}

	var dot, normLeft, normRight float64
	for index := range left {
		l := float64(left[index])
		r := float64(right[index])
		dot += l * r
		normLeft += l * l
		normRight += r * r
	}
	if normLeft == 0 || normRight == 0 {
		return 0, fmt.Errorf("нулевой вектор нельзя сравнить")
	}

	similarity := dot / (math.Sqrt(normLeft) * math.Sqrt(normRight))
	if similarity > 1 {
		return 1, nil
	}
	if similarity < -1 {
		return -1, nil
	}
	return similarity, nil
}

// CosineDistance возвращает косинусное расстояние: 0 — одинаково, 2 — противоположно.
func CosineDistance(left, right []float32) (float64, error) {
	similarity, err := CosineSimilarity(left, right)
	if err != nil {
		return 0, err
	}
	return 1 - similarity, nil
}

// CompareVectors сравнивает два вектора по косинусному сходству.
func CompareVectors(left, right []float32) (float64, error) {
	return CosineSimilarity(left, right)
}
