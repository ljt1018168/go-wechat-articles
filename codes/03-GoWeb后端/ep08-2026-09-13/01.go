// ChanQueue：纯内存队列。消息只活在 RAM 里，进程一死全没。
type ChanQueue struct {
    ch chan string
}

func NewChanQueue(cap int) *ChanQueue {
    return &ChanQueue{ch: make(chan string, cap)}
}

func (q *ChanQueue) Push(s string) { q.ch <- s }
func (q *ChanQueue) Len() int      { return len(q.ch) }
func (q *ChanQueue) Pop() (string, bool) {
    select {
    case s := <-q.ch:
        return s, true
    default:
        return "", false
    }
}

// FileQueue：追加式文件队列。消息落盘，进程重启后还在。
// 用 offset 文件记录「已消费位点」，模拟真实 MQ 的 ack 位点持久化。
type FileQueue struct {
    dir string
    log string
    off int
}

func NewFileQueue(dir string) *FileQueue {
    os.MkdirAll(dir, 0755)
    q := &FileQueue{dir: dir, log: filepath.Join(dir, "queue.log")}
    q.loadOffset()
    return q
}

func (q *FileQueue) Push(s string) error {
    f, err := os.OpenFile(q.log,
        os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    defer f.Close()
    if _, err := f.WriteString(s + "\n"); err != nil {
        return err
    }
    return f.Sync()
}

func (q *FileQueue) Remaining() int { return q.Total() - q.off }

func (q *FileQueue) Consume(n int) {
    q.off += n
    os.WriteFile(filepath.Join(q.dir, "offset.txt"),
        []byte(strconv.Itoa(q.off)), 0644)
}
