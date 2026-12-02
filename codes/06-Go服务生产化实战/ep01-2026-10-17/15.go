// 第一版：key 只有业务维度
return "orders:" + status              // "orders:paid"

// 第二版：key 带上租户
return "orders:" + string(id) + ":" + status   // "orders:<租户>:paid"
