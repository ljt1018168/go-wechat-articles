// Go 1.23.3
type Task struct{ ID int }
type Result struct{ ID, Val int }

func worker(tasks <-chan Task, results chan<- Result, wg *sync.WaitGroup) {
    defer wg.Done()
    for t := range tasks {          // 收到 Task 的那一刻，本 worker 拥有它
        time.Sleep(time.Millisecond) // 模拟一次下游调用
        results <- Result{ID: t.ID, Val: t.ID * 2}
    }
}

func runPipeline(nTasks, nWorkers int) []Result {
    tasks := make(chan Task)
    results := make(chan Result, nTasks) // 缓冲容量=任务数，worker 的 send 永不阻塞

    var wg sync.WaitGroup
    for i := 0; i < nWorkers; i++ {
        wg.Add(1)
        go worker(tasks, results, &wg)
    }

    go func() { // 发任务的 goroutine，发完 close
        for i := 0; i < nTasks; i++ {
            tasks <- Task{ID: i}
        }
        close(tasks)
    }()

    wg.Wait()    // 等所有 worker 处理完（它们的 send 都 happens-before 这里）
    close(results) // 此时 close 是安全的

    collected := make([]Result, 0, nTasks)
    for r := range results {
        collected = append(collected, r)
    }
    return collected
}
