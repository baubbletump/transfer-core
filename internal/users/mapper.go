package users

func ToResponse(user User) *UserResponse {
	return &UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Surname:  user.Surname,
		Birthday: user.Birthday.Format("dd.MM.yyyy"),
	}
}
