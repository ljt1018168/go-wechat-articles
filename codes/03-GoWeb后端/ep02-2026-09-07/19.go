h := Chain(
    handler,
    recoverMW(),   // 最外层：兜住一切 panic
    logging(),     // 包 statusRecorder，记真实状态码
    requestID(),   // 注入 request id
)
