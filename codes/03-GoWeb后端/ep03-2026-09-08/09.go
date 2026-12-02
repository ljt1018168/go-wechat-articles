// 三库各自的写法（模式语法不同，这点本身就是选型成本）：
//   ServeMux : "GET /items/N/{id}"
//   chi      : r.Get("/items/N/{id}", ...)      // 方法单独传
//   httprouter: r.GET("/items/N/:id", ...)      // 用 :id 而非 {id}
