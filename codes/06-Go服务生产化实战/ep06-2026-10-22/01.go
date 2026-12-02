const secret = "It's a Secret to Everybody"

got := sign.Sign(secret, []byte("Hello, World!"))
// want: sha256=757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17
