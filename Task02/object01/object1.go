package object01

/*
定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。在主函数中，
创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
考察点 ：接口的定义与实现、面向对象编程风格。
*/

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (rectangle *Rectangle) Area() float64 {
	return rectangle.Width * rectangle.Height
}

func (rectangle *Rectangle) Perimeter() float64 {
	return 2 * (rectangle.Width + rectangle.Height)
}

type Circle struct {
	Radius float64
}

func (circle *Circle) Area() float64 {
	return 3.14 * circle.Radius * circle.Radius
}

func (circle *Circle) Perimeter() float64 {
	return 2 * 3.14159 * circle.Radius
}
