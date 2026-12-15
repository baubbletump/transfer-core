package users

func ToResponse(user User) *UserResponse {
	return &UserResponse{
		ID:         user.ID,
		Name:       user.Name,
		Surname:    user.Surname,
		Patronymic: user.Patronymic,
		Birthday:   user.Birthday.Format("02.01.2006"),
	}
}
