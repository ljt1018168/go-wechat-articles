// 伪代码：每个函数调用前都做这件事
if stackguard0 == stackPreempt {
    gopreempt_m() // 把 G 切回 _Grunnable，放回队列
}
