if len(s.byID) >= s.maxOrders {
	clear(s.byID)   // 看起来没问题，实际上是 O(n)
}
