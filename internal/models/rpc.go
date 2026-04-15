package models

type CreateUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone,omitempty"`
	Age       int32  `json:"age,omitempty"`
	Status    string `json:"status,omitempty"`
}

type GetUserRequest struct {
	UserID string `json:"user_id"`
}

type UpdateUserRequest struct {
	UserID    string `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone,omitempty"`
	Age       int32  `json:"age,omitempty"`
	Status    string `json:"status,omitempty"`
}

type DeleteUserRequest struct {
	UserID string `json:"user_id"`
}

type UserResponse struct {
	User  *UserData `json:"users,omitempty"`
	Error string    `json:"error,omitempty"`
}

type ListUserResponse struct {
	Users []UserData `json:"users"`
	Error string     `json:"error,omitempty"`
}

type UserData struct {
	UserID    string `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone,omitempty"`
	Age       int32  `json:"age,omitempty"`
	Status    string `json:"status"`
}

type UserEvent struct {
	Type string    `json:"type"`
	User *UserData `json:"user,omitempty"`
}
