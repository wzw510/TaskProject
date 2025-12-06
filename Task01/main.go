package main

import (
	"fmt"
	"sort"
)

func main() {

	/*	nums := []int{4, 1, 2, 1, 2}
		//result := singleNumber1(nums)
		result2 := singleNumber2(nums)
		//fmt.Println("result = ", result)
		fmt.Println("result = ", result2)
	*/

	//isValid("string")

	/*	strs := []string{"flower", "flow", "flight"}
		str := longestCommonPrefix(strs)
		fmt.Println(str)*/

	/*	nums := []int{1, 1, 2}
		num := removeDuplicates(nums)
		fmt.Println("num=", num)*/
	//nums := []int{2, 7, 11, 15}
	//nums := []int{3, 2, 4}
	/*	nums := []int{2, 7, 11, 15}
		target := 9
		result := twoSum(nums, target)
		fmt.Println("result=", result)*/

	i := 5
	var p *int
	p = &i
	changeValue(p)
	fmt.Println("i = ", i)
}

func singleNumber2(nums []int) int {
	result := 0
	for i, num := range nums {
		fmt.Println("i = ", i)
		fmt.Println("num = ", num)
		result ^= num
	}
	return result
}

// 给你一个 非空 整数数组 nums ，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func singleNumber1(nums []int) int {

	var result int
	copymap := make(map[int]int)
	for _, num := range nums {
		value, exist := copymap[num]
		if exist {
			value = value + 1
			copymap[num] = value
		} else {
			copymap[num] = 1
		}
	}
	for k, v := range copymap {
		if v == 1 {
			result = k
		}
	}
	return result
}

/*
给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串 s ，判断字符串是否有效。

有效字符串需满足：

左括号必须用相同类型的右括号闭合。
左括号必须以正确的顺序闭合。
每个右括号都有一个对应的相同类型的左括号。
*/
func isValid(s string) bool {

	/*	fmt.Println("=== 方法1: range 遍历 ===")
		for i, char := range str {
			fmt.Printf("位置 %d: 字符 '%c', Unicode: %U\n", i, char, char)
		}

		fmt.Println("\n=== 方法2: 转换为 rune 切片 ===")
		runes := []rune(str)
		for i, char := range runes {
			fmt.Println(char)
			fmt.Printf("索引 %d: 字符 '%c'\n", i, char)
		}

		fmt.Println("\n=== 统计字符数量 ===")
		count := 0
		for range str { // 不关心具体字符，只计数
			count++
		}
		fmt.Printf("字符串 '%s' 包含 %d 个字符\n", str, count)*/

	if len(s)%2 != 0 {
		return false
	}

	stack := make([]rune, 0)
	pairs := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, char := range s {
		if matching, isRight := pairs[char]; isRight {
			if len(stack) == 0 || stack[len(stack)-1] != matching {
				return false
			} else {
				stack = stack[:len(stack)-1]
			}
		} else {
			stack = append(stack, char)
		}
	}

	return len(stack) == 0

	return true
}

/*
编写一个函数来查找字符串数组中的最长公共前缀。

如果不存在公共前缀，返回空字符串 ""。
示例 1：
输入：strs = ["flower","flow","flight"]
输出："fl"

示例 2：
输入：strs = ["dog","racecar","car"]
输出：""
解释：输入不存在公共前缀。
*/
func longestCommonPrefix(strs []string) string {

	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	firstStr := []rune(strs[0])
	for i := 0; i < len(firstStr); i++ {
		currentChar := firstStr[i]
		for j := 1; j < len(strs); j++ {
			currentStr := []rune(strs[j])
			if i >= len(currentStr) || currentStr[i] != currentChar {
				return string(firstStr[:i])
			}
		}
	}
	return strs[0]
}

/*
给你一个 非严格递增排列 的数组 nums ，请你 原地 删除重复出现的元素，使每个元素 只出现一次 ，返回删除后数组的新长度。元素的 相对顺序 应该保持 一致 。然后返回 nums 中唯一元素的个数。
考虑 nums 的唯一元素的数量为 k。去重后，返回唯一元素的数量 k。
nums 的前 k 个元素应包含 排序后 的唯一数字。下标 k - 1 之后的剩余元素可以忽略。
判题标准:
系统会用下面的代码来测试你的题解:
int[] nums = [...]; // 输入数组
int[] expectedNums = [...]; // 长度正确的期望答案
int k = removeDuplicates(nums); // 调用
assert k == expectedNums.length;
for (int i = 0; i < k; i++) {
assert nums[i] == expectedNums[i];
}
*/
func removeDuplicates(nums []int) int {
	slow := 0
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast]
		}
	}
	return slow + 1
}

/*
给定一个表示 大整数 的整数数组 digits，其中 digits[i] 是整数的第 i 位数字。这些数字按从左到右，从最高位到最低位排列。这个大整数不包含任何前导 0。

将大整数加 1，并返回结果的数字数组。
*/
func plusOne(digits []int) []int {

	n := len(digits)
	for i := n - 1; i >= 0; i-- {
		digits[i]++
		if digits[i] < 10 {
			return digits
		}
		digits[i] = 0
	}
	return append([]int{1}, digits...)
}

/*
给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出 和为目标值 target  的那 两个 整数，并返回它们的数组下标。

你可以假设每种输入只会对应一个答案，并且你不能使用两次相同的元素。

你可以按任意顺序返回答案。
*/
func twoSum(nums []int, target int) []int {

	for i := 0; i < len(nums)-1; i++ {
		num := nums[i]
		for j := i + 1; j < len(nums); j++ {
			if num+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return []int{}
}

/*
以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。请你合并所有重叠的区间，并返回 一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间 。
示例 1：

输入：intervals = [[1,3],[2,6],[8,10],[15,18]]
输出：[[1,6],[8,10],[15,18]]
解释：区间 [1,3] 和 [2,6] 重叠, 将它们合并为 [1,6].
示例 2：

输入：intervals = [[1,4],[4,5]]
输出：[[1,5]]
解释：区间 [1,4] 和 [4,5] 可被视为重叠区间。
示例 3：

输入：intervals = [[4,7],[1,4]]
输出：[[1,7]]
解释：区间 [1,4] 和 [4,7] 可被视为重叠区间。
*/
func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})
	result := [][]int{}
	current := intervals[0]
	for i := 1; i < len(intervals); i++ {
		if current[1] >= intervals[i][0] {
			if current[1] < intervals[i][1] {
				current[1] = intervals[i][1]
			}
		} else {
			result = append(result, current)
			current = intervals[i]
		}
	}
	result = append(result, current)
	return result
}

func changeValue(i *int) {
	*i = *i + 10
}
