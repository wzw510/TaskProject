package pointer02

/*
题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
考察点 ：指针运算、切片操作。
*/
func ChangeSliceValue(slicePtr *[]int) {
	for i := 0; i < len(*slicePtr); i++ {
		(*slicePtr)[i] = (*slicePtr)[i] * 2
	}
}
