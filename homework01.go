package main

import (
	"fmt"
	"sort"
)

// Single Number
func singleNumber(nums []int) int {
	// var countMap map[int]int
	// fmt.Printf("声明但不初始化: %v, nil: %t\n", countMap, countMap == nil)
	// countMap = make(map[int]int)
	// countMap[0] = 1
	// countMap[1] = 2
	// fmt.Printf("添加后: %v\n", countMap)

	//使用map记录每个数字出现的次数
	countMap := make(map[int]int)

	//遍历数字，统计每个数字出现的次数
	for _, num := range nums {
		countMap[num]++
	}

	//fmt.Printf("元素计数: %v\n", countMap)

	//遍历map，找到出现次数为1的元素
	for num, count := range countMap {
		if count == 1 {
			return num
		}
	}

	return -1

}

// isPalindrome
func isPalindrome(x int) bool {
	//负数不是回文数
	if x < 0 {
		return false
	}
	//0到9为回文数
	if x >= 0 && x < 10 {
		return true
	}
	//以0结尾的数字不是回文数(除了0本身)
	if x%10 == 0 {
		return false
	}

	revertedNumber := 0

	//当原始数字大于反转后的数字时,继续反转
	for x > revertedNumber {
		//取最后一位数字加到反转数字的末尾
		revertedNumber = revertedNumber*10 + x%10
		//去掉最后一位数字
		x /= 10
	}

	return x == revertedNumber || x == revertedNumber/10
}

// is Valid Parentheses
func isValid(s string) bool {
	//奇数字符串返回false
	if len(s)%2 == 1 {
		return false
	}

	// 用切片模拟一个字符栈
	stack := []rune{}

	//定义括号匹配映射
	pairs := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}
	//遍历字符串中的每个字符
	for _, ch := range s {
		//判断字符串
		switch ch {
		//左括号
		case '(', '{', '[':
			stack = append(stack, ch)
		//右括号
		case ')', '}', ']':
			if len(stack) == 0 {
				return false
			}
			//获取栈顶元素
			top := stack[len(stack)-1]
			//检查栈顶左括号是否与当前右括号匹配
			if top != pairs[ch] {
				return false //括号类型不匹配
			}

			stack = stack[:len(stack)-1]

		}
	}

	return len(stack) == 0
}

// longest Common prefix
func lcp(strs []string) string {
	if len(strs) == 0 {
		return "无公共前缀"
	}

	//以第一个字符串为基准
	prefix := strs[0]
	//遍历数组中的每个字符串
	for i := 0; i < len(strs); i++ {
		//比较当前前缀与当前字符串
		for j := 0; j < len(prefix); j++ {
			//如果当前字符串比前缀短，或者字符不匹配
			if j >= len(strs[i]) || strs[i][j] != prefix[j] {
				prefix = prefix[:j] //截断前缀
				break
			}
		}

		if prefix == "" {
			return "无公共前缀"
		}
	}

	return prefix

}

// Plus One
func plusOne(digits []int) []int {
	n := len(digits)

	//从后往前遍历
	for i := n - 1; i >= 0; i-- {
		//如果当前位小于9,直接加一返回
		if digits[i] < 9 {
			digits[i]++
			return digits
		}

		digits[i] = 0
	}

	return append([]int{1}, digits...)
}

// Remove Duplicates
func removeDuplicates(nums []int) int {
	//处理边界
	if len(nums) == 0 {
		return 0
	}

	//慢指针i，记录不重复元素的位置
	i := 0

	//快指针j，遍历整个数组
	for j := 1; j < len(nums); j++ {
		//当发现不重复的元素时
		if nums[j] != nums[i] {
			//将不重复元素移到正确为止
			i++
			nums[i] = nums[j]
		}
	}
	//新数组长度为i+1
	return i + 1
}

// Merge Intervals
func merge(intervals [][]int) [][]int {
	//如果区间数组为空或只有一个区间，直接返回
	if len(intervals) < 2 {
		return intervals
	}

	//按区间的起始位置进行排序
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	//初始化结果数组，先将第一个区间加入
	result := [][]int{intervals[0]}

	//遍历排序后的区间数组
	for i := 0; i < len(intervals); i++ {
		current := intervals[i]
		last := result[len(result)-1] //结果数组中最后一个区间
		//如果当前区间与最后一个区间有重叠
		if current[0] <= last[1] {
			//合并区间：取结束时间的较大值
			if current[1] > last[1] {
				last[1] = current[1]
			}
		} else {
			//没有重叠,直接添加当前区间到结果
			result = append(result, current)
		}
	}

	return result

}

//Two Sum
func twoSum(nums []int,target int) []int {

	numMap := make(map[int]int)

	for i,num := range nums {
		//计算差值
		complement := target -num
		//检查差值是否存在map当中
		idx,exists := numMap[complement]
		if exists {
			//找到匹配，返回两个索引
			return []int{idx, i}
		}
		//将当前数字和索引存入map
		numMap[num] = i
	}

	return []int{}
}

 func main() {
	fmt.Println("\n=== 只出现一次的数字 ===")
	//singleNumber
	nums := []int{2, 2, 1, 3, 3}
	fmt.Printf("数组 %v 中只出现一次的数字是: %d\n", nums, singleNumber(nums))

	fmt.Println("\n=== 回文数 ===")
	//isPalindrome
	isPalindromeTest := []struct {
		num      int
		expected bool
	}{
		{121, true},
		{-121, false},
		{10, false},
		{0, true},
		{12321, true},
		{12345, false},
		{1221, true},
		{123321, true},
		{1234321, true},
	}

	for _, tc := range isPalindromeTest {
		result := isPalindrome(tc.num)
		fmt.Printf("数字 %d 是否是回文数: %v\n",
			tc.num, result)
	}

	fmt.Println("\n=== 有效的括号 ===")
	isValidTest := []string{
		"()",     // true
		"()[]{}", // true
		"(]",     // false
		"([)]",   // false
		"{[]}",   // true
		"{[()]}", // true
		"]",      // false
		"[",      // false
		"([)",    // false
	}

	for _, test := range isValidTest {
		fmt.Printf("输入: %-10s 是否有效括号: %v\n", test, isValid(test))
	}

	fmt.Println("\n=== 最长公共前缀 ===")
	lcpTest := []struct {
		input    []string
		expected string
	}{
		{[]string{"flower", "flow", "flight"}, "fl"},
		{[]string{"dog", "racecar", "car"}, ""},
		{[]string{"", "b", "c"}, ""},
		{[]string{"a"}, "a"},
		{[]string{"abc", "abc", "abc"}, "abc"},
		{[]string{"flower", "flower", "flower", "flower"}, "flower"},
		{[]string{"interspecies", "interstellar", "interstate"}, "inters"},
		{[]string{}, ""},
		{[]string{"a", "b", "c"}, ""},
	}

	for _, tc := range lcpTest {
		result := lcp(tc.input)

		fmt.Printf("输入: %-10s 前缀: %-10s\n",
			tc.input, result)
	}

	fmt.Println("\n=== 加一 ===")
	plusOneTest := [][]int{
		{1, 2, 3},
		{4, 3, 2, 1},
		{9},
		{9, 9, 9},
		{0},
		{1, 9, 9},
		{8, 9, 9, 9},
	}

	for _, digits := range plusOneTest {
		digitsCopy := make([]int, len(digits))
		copy(digitsCopy, digits)
		result := plusOne(digitsCopy)
		// fmt.Printf("测试用例 %d: %v -> %v\n", i+1, digits, result)
		fmt.Printf("%v + 1 = %v\n", digits, result)
	}

	fmt.Println("\n=== 删除有序数组中的重复项 ===")
	rdTest := [][]int{
		{1, 1, 2},
		{0, 0, 1, 1, 1, 2, 2, 3, 3, 4},
		{1, 2, 3, 4, 5},
		{1, 1, 1, 1, 1},
		{},
		{1},
		{1, 2, 2, 3, 3, 3, 4, 4, 4, 4},
	}

	for _, nums := range rdTest {
		original := make([]int, len(nums))
		copy(original, nums)

		newLength := removeDuplicates(nums)
		// 输出结果
		fmt.Printf("原数组: %v\n", original)
		fmt.Printf("新长度: %d\n", newLength)
		fmt.Printf("去重后前 %d 个元素: %v\n\n", newLength, nums[:newLength])

	}

	fmt.Println("\n=== 合并区间 ===")
	mergeTest := []struct {
		intervals [][]int
		expected  [][]int
	}{
		{
			intervals: [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}},
			expected:  [][]int{{1, 6}, {8, 10}, {15, 18}},
		},
		{
			intervals: [][]int{{1, 4}, {4, 5}},
			expected:  [][]int{{1, 5}},
		},
		{
			intervals: [][]int{{1, 4}, {0, 4}},
			expected:  [][]int{{0, 4}},
		},
		{
			intervals: [][]int{{1, 4}, {2, 3}},
			expected:  [][]int{{1, 4}},
		},
		{
			intervals: [][]int{{1, 4}, {0, 0}},
			expected:  [][]int{{0, 0}, {1, 4}},
		},
		{
			intervals: [][]int{{1, 4}, {0, 2}, {3, 5}},
			expected:  [][]int{{0, 5}},
		},
		{
			intervals: [][]int{{2, 3}, {4, 5}, {6, 7}, {8, 9}, {1, 10}},
			expected:  [][]int{{1, 10}},
		},
	}

	for i, tc := range mergeTest {
		result := merge(tc.intervals)
		//检查结果是否正确
		correct := len(result) == len(tc.expected)
		if correct {
			for j := range result {
				if result[j][0] != tc.expected[j][0] || result[j][1] != tc.expected[j][1] {
					correct = false
					break
				}
			}
		}

		status := "✓"
		if !correct {
			status = "✗"
		}

		fmt.Printf("测试 %d %s:\n", i+1, status)
		fmt.Printf("  输入: %v\n", tc.intervals)
		fmt.Printf("  输出: %v\n", result)
		fmt.Printf("  预期: %v\n\n", tc.expected)
	}

	fmt.Println("\n=== 两数之和 ===")
	twoSumTest := []struct {
		nums []int
		target int
		expect []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
        {[]int{3, 2, 4}, 6, []int{1, 2}},
        {[]int{3, 3}, 6, []int{0, 1}},
        {[]int{0, 4, 3, 0}, 0, []int{0, 3}},
        {[]int{-1, -2, -3, -4, -5}, -8, []int{2, 4}},
	}

	for i, tc := range twoSumTest {
		result := twoSum(tc.nums, tc.target)

		success := len(result) == 2 &&
					nums[result[0]]+nums[result[1]] == tc.target

		status := "✓"
        if !success {
            status = "✗"
        }
        
        fmt.Printf("测试 %d %s:\n", i+1, status)
        fmt.Printf("  数组: %v, 目标值: %d\n", tc.nums, tc.target)
        fmt.Printf("  结果索引: %v\n", result)
        if len(result) == 2 {
            fmt.Printf("  验证: %d + %d = %d\n", 
                tc.nums[result[0]], tc.nums[result[1]], tc.target)
        }
        fmt.Println()		
	}


}
