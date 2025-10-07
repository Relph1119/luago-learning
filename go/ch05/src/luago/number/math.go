package number

import "math"

// 整数整除函数
func IFloorDiv(a, b int64) int64 {
	if a > 0 && b > 0 || a < 0 && b < 0 || a%b == 0 {
		return a / b
	} else {
		return a/b - 1
	}
}

// 浮点数整除函数
func FFloorDiv(a, b float64) float64 {
	return math.Floor(a / b)
}

// 整数取模函数
func IMod(a, b int64) int64 {
	return a - IFloorDiv(a, b)*b
}

// 浮点数取模函数
func FMod(a, b float64) float64 {
	return a - math.Floor(a/b)*b
}

// 左移函数
func ShiftLeft(a, n int64) int64 {
	if n >= 0 {
		return a << uint64(n)
	} else {
		return ShiftRight(a, -n)
	}
}

// 右移函数
func ShiftRight(a, n int64) int64 {
	if n >= 0 {
		return int64(uint64(a) >> uint64(n))
	} else {
		return ShiftLeft(a, -n)
	}
}

// 浮点数转换为整数
func FloatToInteger(f float64) (int64, bool) {
	i := int64(f)
	return i, float64(i) == f
}
