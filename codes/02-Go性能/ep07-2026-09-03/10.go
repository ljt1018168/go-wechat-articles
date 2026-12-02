// src/runtime/proc.go
func runqput(pp *p, gp *g, next bool) {
    ...
    if next {
    retryNext:
        oldnext := pp.runnext
        if !pp.runnext.cas(oldnext, guintptr(unsafe.Pointer(gp))) {
            goto retryNext
        }
        ...
    }
}
