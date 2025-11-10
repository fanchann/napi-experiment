package helper

func Add(a, b int32) int32 { return a + b }
func Sub(a, b int32) int32 { return a - b }
func Mul(a, b int32) int32 { return a * b }
func Div(a, b int32) int32 {
	if b == 0 {
		return 0
	}
	return a / b
}
func Mod(a, b int32) int32 {
	if b == 0 {
		return 0
	}
	return a % b
}
