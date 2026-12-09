package main

type ErrInternal struct {
	Name string
	code int
}

func (e ErrInternal) Error() string {
	return e.Name
}

func CreateError() error {
	return &ErrInternal{
		Name: "Access",
		code: 403,
	}

}
