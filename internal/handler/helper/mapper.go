package helper

import (
	"github.com/anlukk/denet-test-task/internal/entities/models"
	"github.com/anlukk/denet-test-task/internal/entities/dto"
)

func ToUserDTO(user *models.User) *dto.UserDTO {
	return &dto.UserDTO{
		ID:         user.ID,
		Username:   user.Username,
		Password:   user.Password,
	}
}

func ToModelUser(userDTO *dto.UserDTO) *models.User {
	return &models.User{
		ID:         userDTO.ID,
		Username:   userDTO.Username,
		Password:   userDTO.Password,
	}
}

func ToModelUserList(userDTOList []*dto.UserDTO) []*models.User {
	users := make([]*models.User, len(userDTOList))
	for i, userDTO := range userDTOList {
		users[i] = ToModelUser(userDTO)
	}
	return users
}

func ToUserDTOList(userList []*models.User) []*dto.UserDTO {
	userDTOList := make([]*dto.UserDTO, len(userList))
	for i, user := range userList {
		userDTOList[i] = ToUserDTO(user)
	}
	return userDTOList
}
