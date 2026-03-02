package main

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// 指针
// 值传递
func addByValue(num int) {
	num += 10
}

// 引用传递
func addByReference(num *int) {
	*num += 10
}

// 切片传递
func multiplySliceByTwo(slicePtr *[]int) {
	//解引用指针获取切片
	slice := *slicePtr

	//遍历切片，将每个元素乘以2
	for i := 0; i < len(slice); i++ {
		slice[i] = slice[i] * 2
	}
}

// Goroutine
// 打印1到10的奇数
func printOddNumbers(wg *sync.WaitGroup) {
	//协程结束式通知WaitGroup
	defer wg.Done()
	for i := 1; i <= 10; i += 2 {
		fmt.Printf("奇数：%d\n", i)
	}
}

// 打印2到10的偶数
func printEvenNumber(wg *sync.WaitGroup) {
	//协程结束式通知WaitGroup
	defer wg.Done()
	for i := 2; i <= 10; i += 2 {
		fmt.Printf("偶数：%d\n", i)
	}
}

// 统计每个任务的执行时间
type Task func() error

type TaskScheduler struct {
	tasks []Task
	wg    sync.WaitGroup
}

func (ts *TaskScheduler) AddTask(task Task) {
	ts.tasks = append(ts.tasks, task)
}

func (ts *TaskScheduler) Run() []time.Duration {
	//创建一个与任务数量相同长度的time.Duration切片，用于存储每个任务的执行时间
	durations := make([]time.Duration, len(ts.tasks))
	//遍历任务列表，为每个任务启动一个协程
	for i, task := range ts.tasks {
		//在每个协程开始前，计数+1
		ts.wg.Add(1)
		go func(index int, t Task) {
			//完成后计数减一
			defer ts.wg.Done()
			//记录开始时间
			start := time.Now()
			//执行任务函数
			err := t()
			//计算执行耗时
			duration := time.Since(start)
			//存储耗时到对应为止
			durations[index] = duration

			if err != nil {
				fmt.Printf("任务 %d 执行失败: %v\n", index, err)
			} else {
				fmt.Printf("任务 %d 执行完成, 耗时: %v\n", index, duration)
			}
		}(i, task) //传递参数避免闭包捕获问题
	}

	ts.wg.Wait()
	return durations
}

// 面向对象1
// 定义Shape接口
type Shape interface {
	Area() float64
	Perimeter() float64
}

// 定义Rectangle结构体
type Rectangle struct {
	Width  float64
	Height float64
}

// Rectangle实现Shape接口
// 计算矩形面积
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// 计算矩形周长
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// 定义Circle结构体
type Circle struct {
	Radius float64
}

// Circle实现Shape接口
func (c Circle) Area() float64 {
	//圆的面积πR平方
	return math.Pi * c.Radius * c.Radius
}

// 计算圆周长
func (c Circle) Perimeter() float64 {
	//圆的周长2πR
	return 2 * math.Pi * c.Radius
}

func PrintShapeInfo(s Shape, name string) {
	fmt.Printf("%s:\n", name)
	fmt.Printf("  面积: %.2f\n", s.Area())
	fmt.Printf("  周长: %.2f\n", s.Perimeter())
	fmt.Println()
}

// 面向对象2
// 创建Person结构体
type Person struct {
	Name string
	Age  int
}

// 创建Employee结构体
type Employee struct {
	Person     //嵌入Persong
	EmployeeID string
	Department string
	Salary     float64
}

func (e Employee) PrintInfo() {
	fmt.Println("=== 员工信息 ===")
	fmt.Printf("姓名：%s\n", e.Name)
	fmt.Printf("年龄：%d\n", e.Age)
	fmt.Printf("员工ID：%s\n", e.EmployeeID)
	fmt.Printf("部门：%s\n", e.Department)
	fmt.Printf("薪资：%.2f\n", e.Salary)
}

// Channel
// 生产者协程：生成1-10的整数并发送到通道
func producer(ch chan<- int) {
	//发送完成后关闭通道，通知接收方没有更多数据
	defer close(ch)

	fmt.Println("生产者开始发送数据...")
	for i := 1; i <= 10; i++ {
		//模拟一些处理时间
		time.Sleep(100 * time.Microsecond)

		fmt.Printf("生产者发送： %d\n", i)
		ch <- i //发送整数到通道
	}
	fmt.Println("生产者完成数据发送")
}

// 消费者协程：从通道接收整数并打印
func consumer(ch <-chan int, done chan<- bool) {
	defer func() {
		done <- true //通知主协程已完成
	}()

	fmt.Println("消费者开始接收数据...")
	//使用for-range循环从通道接收数据，知道通道关闭
	for num := range ch {
		//模拟一些处理时间
		time.Sleep(150 * time.Microsecond)

		fmt.Printf("消费者接收：%d\n", num)
	}
	fmt.Println("消费者完成数据接收")
}

// 生产者协程：向通道发送100个整数
func bufferProducer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done() //协程结束时通知WaitGroup
	defer close(ch) //发送完成后关闭通道

	fmt.Println("生产者开始发送数据...")
	for i := 1; i <= 100; i++ {
		ch <- i //发送整数到通道
		fmt.Printf("生产者发送： %d\n", i)
		time.Sleep(50 * time.Millisecond) //模拟生成耗时
	}
	fmt.Println("生产者完成数据发送，已关闭通道")
}

// 消费者协程：从通道接收100个整数并打印
func bufferConsumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done() //协程结束时通知WaitGroup

	fmt.Println("消费者开始接收数据...")
	count := 0
	//使用for-range循环从通道接收数据，直到通道关闭
	for num := range ch { //自动检测通道关闭
		fmt.Printf("消费者接收：%d\n", num)
		count++
		//模拟一些处理时间
		time.Sleep(100 * time.Microsecond)
	}
	fmt.Println("消费者完成数据接收，共接收 %d 个整数\n", count)
}

// 锁机制
// Counter结构体，包含一个受互斥锁保护的值
type Counter struct {
	value int        //计数值
	mu    sync.Mutex //互斥锁，用于保护value
}

// Increment方法：安全地递增计数器
func (c *Counter) Increment() {
	c.mu.Lock()         //获取锁
	defer c.mu.Unlock() //确保锁被释放
	c.value++           //递增操作
}

// GetValue方法：安全地获取计数器的值
func (c *Counter) GetValue() int {
	c.mu.Lock()         //获取锁
	defer c.mu.Unlock() //确保锁被释放
	return c.value
}

// 使用原子操作实现无锁计数器
// 并发递增计数器
func concurrentIncrement(counter *int64, wg *sync.WaitGroup, numGoroutines, incrementsPerGoroutine int) {
	//启动指定数量的goroutine
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			//每个goroutine递增指定次数
			for j := 0; j < incrementsPerGoroutine; j++ {
				atomic.AddInt64(counter, 1) //原子操作递增
			}
		}()
	}
}

func main() {
	fmt.Println("\n=== 指针 ===")
	fmt.Println("\n=== 指针：值传递 ===")
	numValue := 5
	fmt.Println("before =", numValue)
	addByValue(numValue)
	fmt.Println("after =", numValue)

	fmt.Println("\n=== 指针：引用传递 ===")
	numRef := 5
	fmt.Println("before =", numRef)
	addByReference(&numRef)
	fmt.Println("after =", numRef)

	fmt.Println("\n=== 指针：切片传递 ===")
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println("before =", numbers)
	multiplySliceByTwo(&numbers)
	fmt.Println("after =", numbers)

	fmt.Println("\n=== Goroutine ===")
	// 使用WaitGroup等待两个协程完成
	var wg sync.WaitGroup
	// 启动奇数打印协程
	wg.Add(1)
	go printOddNumbers(&wg)
	// 启动偶数打印协程
	wg.Add(1)
	go printEvenNumber(&wg)
	// 等待两个协程完成
	wg.Wait()
	fmt.Println("所有数字打印完成")

	fmt.Println("\n统计每个任务执行的时间")
	//创建调度器
	scheduler := TaskScheduler{}

	//定义任务
	task0 := func() error {
		time.Sleep(1 * time.Second)
		fmt.Println("任务0: 处理数据...")
		return nil
	}

	task1 := func() error {
		time.Sleep(500 * time.Millisecond)
		fmt.Println("任务1: 发送网络请求...")
		return nil
	}

	task2 := func() error {
		time.Sleep(2 * time.Second)
		fmt.Println("任务2: 写入数据库...")
		return nil
	}

	task3 := func() error {
		time.Sleep(300 * time.Millisecond)
		fmt.Println("任务3: 计算统计信息...")
		return nil
	}

	//添加任务
	scheduler.AddTask(task0)
	scheduler.AddTask(task1)
	scheduler.AddTask(task2)
	scheduler.AddTask(task3)

	// 执行任务
	fmt.Println("开始并发执行任务...")
	//记录开始时间点
	// start := time.Now()
	//并发执行所有任务
	// durations := scheduler.Run()
	//计算从开始到结束的总耗时(因为是并行执行，所以总耗时就是执行时间最长的那个任务的时间)
	// totalTime := time.Since(start)

	// 输出统计信息
	// fmt.Printf("\n=== 执行结果 ===\n")
	// for i, d := range durations {
	// 	fmt.Printf("任务 %d 执行时间: %v\n", i+1, d)
	// }

	// var totalDuration time.Duration
	// for _, d := range durations {
	// 	totalDuration += d
	// }

	// fmt.Printf("\n总执行时间: %v\n", totalTime)
	// fmt.Printf("串行执行预计时间: %v\n", totalDuration)
	// fmt.Printf("并发加速比: %.2f倍\n", float64(totalDuration)/float64(totalTime))

	fmt.Println("\n=== 面向对象之一 ===")

	rect := Rectangle{
		Width:  5.0,
		Height: 3.0,
	}

	circle := Circle{
		Radius: 4.0,
	}

	PrintShapeInfo(rect, "矩形")
	PrintShapeInfo(circle, "圆形")

	fmt.Println("\n=== 面向对象之二 ===")

	person := Person{
		Name: "张三",
		Age:  30,
	}

	employee := Employee{
		Person:     person,
		EmployeeID: "E001",
		Department: "技术部",
		Salary:     15000,
	}

	employee.PrintInfo()

	// fmt.Println("\n=== Channel之一 ===")
	//创建一个无缓冲的整数通道
	// ch := make(chan int)

	//创建等待组，用于等待所有协程完成
	// done := make(chan bool)

	//启动生产者协程：生成1-10的整数并发送到通道
	// go producer(ch)

	//启动消费者协程：从通道接收整数并打印
	// go consumer(ch, done)

	//等待消费者完成
	// <-done
	// fmt.Println("所以数字已处理完成")

	fmt.Println("\n=== Channel之二 ===")
	//创建带有缓冲的通道
	bufferSize := 10
	bufferCh := make(chan int, bufferSize)

	//使用sync.WaitGroup等待所有协程完成
	var bufferWg sync.WaitGroup

	//启动生产者协程
	bufferWg.Add(1) //生产者计数+1
	go bufferProducer(bufferCh, &bufferWg)

	//启动消费者协程
	bufferWg.Add(1) //消费者计数+1
	go bufferConsumer(bufferCh, &bufferWg)

	//等待所有协程完成
	bufferWg.Wait()
	fmt.Println("所有整数已生产并消费完成！")

	fmt.Println("\n=== 锁机制之一 ===")
	//创建带互斥锁的计数器
	counter := &Counter{
		value: 0,
		mu:    sync.Mutex{},
	}

	//使用WaitGroup等待所有协程完成
	var swg sync.WaitGroup

	//记录开始时间
	sstartTime := time.Now()

	//启动10个协程
	for i := 0; i < 10; i++ {
		swg.Add(1) //每启动一个协程，WaitGroup计数器加1

		go func(id int) {
			defer swg.Done() //协程完成时计数器减1

			//每个协程递增1000次
			for j := 0; j < 1000; j++ {
				counter.Increment()
			}

			fmt.Printf("协程 %d 完成\n", id)
		}(i)
	}

	//等待所以协程完成
	swg.Wait()

	//计算执行时间
	elapsedTime := time.Since(sstartTime)

	//输出最终结果
	fmt.Printf("\n最终计数器值: %d\n", counter.GetValue())
	fmt.Printf("理论正确值: %d\n", 10*1000)
	fmt.Printf("执行时间: %v\n", elapsedTime)

	// 验证结果是否正确
	if counter.GetValue() == 10000 {
		fmt.Println("✓ 结果正确!")
	} else {
		fmt.Printf("✗ 结果错误! 应该是 10000\n")
	}

	fmt.Println("\n=== 锁机制之二 ===")
	var nscounter int64
	var nswg sync.WaitGroup

	//调用函数：10个goroutine，每个递增1000次
	concurrentIncrement(&nscounter, &nswg, 10, 1000)

	nswg.Wait()
	fmt.Printf("计数器的最终值: %d\n", atomic.LoadInt64(&nscounter))
}
