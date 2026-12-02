cents, err = strconv.ParseInt(fracPart, 10, 64)
if err != nil || cents < 0 {
	return 0, fmt.Errorf("%q: %w", s, ErrFormat)
}
