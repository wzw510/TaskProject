package main

import (
	"TaskProject/Task02/channel02"
)

func main() {
	/*	i := 5
		pointer01.ChangePointValue(&i)
		fmt.Println("i = ", i)*/

	/*numbers := []int{10, 20, 30}
	fmt.Println("修改前:", numbers) // [10 20 30]
	pointer02.ChangeSliceValue(&numbers)
	fmt.Println("修改后:", numbers) // [20 40 60]*/

	/*	goroutine01.PrintNum()
		//time.Sleep(time.Second * 5)

		rect := &object01.Rectangle{Width: 5, Height: 3}
		circle := &object01.Circle{Radius: 4}

		// 使用接口
		var shape object01.Shape

		// 测试矩形
		shape = rect
		fmt.Printf("矩形面积: %.2f\n", shape.Area())
		fmt.Printf("矩形周长: %.2f\n", shape.Perimeter())

		fmt.Println()

		// 测试圆形
		shape = circle
		fmt.Printf("圆形面积: %.2f\n", shape.Area())
		fmt.Printf("圆形周长: %.2f\n", shape.Perimeter())

		// 创建 Employee 实例
		emp1 := o2.Employee{
			Person: o2.Person{
				Name: o2.Name{"张三"},
				Age:  o2.Age{28},
			},
			EmployeeID: 1001,
		}

		// 另一种创建方式
		emp2 := o2.Employee{
			Person: o2.Person{
				Name: o2.Name{"李四"},
				Age:  o2.Age{32},
			},
			EmployeeID: 1002,
		}

		// 调用方法
		emp1.PrintInfo()
		emp2.PrintInfo()*/

	//lock01.Count()
	//lock02.AtomicCount()

	//channel01.Chal1()
	channel02.BufferedChannelExample()
}
