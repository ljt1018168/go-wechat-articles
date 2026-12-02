// Omit cases without channels from the poll and lock orders.
if cas.c == nil {
    cas.elem = nil // allow GC
    continue
}
