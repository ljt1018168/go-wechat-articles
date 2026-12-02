body := &bodyEOFSignal{
	body: resp.Body,
	earlyCloseFn: func() error {
		waitForBodyRead <- false   // Close 了，但没读到 EOF
		<-eofc
		return nil
	},
	fn: func(err error) error {
		isEOF := err == io.EOF
		waitForBodyRead <- isEOF   // 读到了 EOF
		if isEOF {
			<-eofc
		}
		return err
	},
}
