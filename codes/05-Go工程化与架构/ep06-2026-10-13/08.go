// clientconn.go:262
// Deprecated: use NewClient instead.  Will be supported throughout 1.x.
func Dial(target string, opts ...DialOption) (*ClientConn, error)

// dialoptions.go:400
// Deprecated: use WithTransportCredentials and insecure.NewCredentials() instead.
func WithInsecure() DialOption

// dialoptions.go:368
// Deprecated: this DialOption is not supported by NewClient.
func WithBlock() DialOption
