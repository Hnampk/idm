package logic

import "context"

type CreateAccountArgs struct {
	Username string
	Password string
}

type User struct {
	ID       uint64
	Username string
}

type LoginArgs struct {
	Username string
	Password string
}

type Account interface {
	CreateAccount(ctx context.Context, args CreateAccountArgs) (User, error)
	Login(ctx context.Context, args CreateAccountArgs) (User, error)
}

type account struct {
}

func NewAccount() Account {
	return &account{}
}

func (a account) CreateAccount(ctx context.Context, args CreateAccountArgs) (User, error) {
	return User{}, nil
}
func (a account) Login(ctx context.Context, args CreateAccountArgs) (User, error) {

	return User{}, nil
}
