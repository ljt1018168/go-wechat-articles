func (p *Pool) Get() any {
    l, _ := p.pin()
    x := l.private            // 1. 自己 P 的私有槽，最快、无锁
    l.private = nil
    if x == nil {
        x, _ = l.shared.popHead()  // 2. 自己 P 的共享队列
    }
    if x == nil {
        x = p.stealFromOtherP()    // 3. 偷别的 P 的共享队列（popTail）
    }
    if x == nil {
        x = p.getFromVictim()      // 4. victim cache，上一个 GC 周期遗留
    }
    if x == nil && p.New != nil {
        x = p.New()                // 5. 都没有，才新建
    }
    return x
}
