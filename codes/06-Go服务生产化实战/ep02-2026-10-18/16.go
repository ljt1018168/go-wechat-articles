if verr := c.Validate(); verr != nil {
	if m, ok := verr.(interface{ Unwrap() []error }); ok {
		errs = append(errs, m.Unwrap()...)
	} else {
		errs = append(errs, verr)
	}
}
return c, errors.Join(errs...)
