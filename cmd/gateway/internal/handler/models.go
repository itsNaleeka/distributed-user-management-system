package handler

type CreateUserRequest struct {
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Phone     string `json:"phone,omitempty"`
	Age       int32  `json:"age,omitempty" validate:"omitempty,gte=0,lte=150"`
	Status    string `json:"status,omitempty" validate:"omitempty,oneof=Active Inactive"`
}

type UpdateUserRequest struct {
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Phone     string `json:"phone,omitempty"`
	Age       int32  `json:"age,omitempty" validate:"omitempty,gte=0,lte=150"`
	Status    string `json:"status,omitempty" validate:"omitempty,oneof=Active Inactive"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
