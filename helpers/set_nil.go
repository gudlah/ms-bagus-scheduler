package helpers

func NilIfEmptyString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func NilIfZeroInt(i int) *int {
	if i == 0 {
		return nil
	}
	return &i
}
