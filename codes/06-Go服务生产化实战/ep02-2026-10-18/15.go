errs = append(errs, c.Validate())
return c, errors.Join(errs...)
