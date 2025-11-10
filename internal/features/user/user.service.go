package user

import (
	"StockManagementServer/internal/config"
	"StockManagementServer/internal/model"
	"StockManagementServer/pkg/helper"
	"time"

	dt "github.com/TransTRACK-ID/go-datatable"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repository IRepository
	cfg        config.App
}

func (service *UserService) Index(request *helper.PaginationRequest) (*helper.IndexResponse, error) {
	// Use repository here
	dtRequest := dt.Request{
		Page:          request.Page,
		PageSize:      request.PageSize,
		SearchColumns: request.SearchColumns,
		SearchValue:   request.SearchValue,
		FilterColumns: request.FilterColumns,
		FilterValue:   request.FilterValue,
		Sort:          request.Sort,
		Order:         request.Order,
	}
	paginated, err := service.repository.GetPaginated(&dtRequest)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	result := make([]*UserResponse, 0)
	for _, user := range paginated.Records {
		result = append(result, NewUserResponse(&user))
	}

	return &helper.IndexResponse{
		List: result,
		Pagination: &helper.PaginationResponse{
			TotalCount: paginated.TotalCount,
			TotalPages: paginated.TotalPages,
			Page:       paginated.Page,
			PageSize:   paginated.PageSize,
		},
	}, nil
}

func (service *UserService) Store(request *CreateUserRequest) (*UserResponse, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		helper.Exception(err)
		return nil, err
	}

	// First, create an empty user for checking if email exists
	user := &model.User{}
	if err := service.repository.FindByEmail(request.Email, user); err != nil {
		return nil, err
	}
	if user.Email != "" {
		return nil, helper.NewCustomError(400, "User already exist")
	}

	// Now create a new user with the data from request
	user = &model.User{
		Email:     request.Email,
		Password:  string(hashedPassword),
		FirstName: request.FirstName,
		LastName:  request.LastName,
		RoleID:    request.RoleID.UUID,
	}

	tx, err := helper.BeginTx(config.GetDBConnection())
	if err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(400, "Failed to begin transaction")
	}

	// save to repository
	if err := service.repository.Create(tx, user); err != nil {
		helper.Exception(err)
		return nil, err
	}

	if err := helper.Commit(tx); err != nil {
		helper.Exception(err)
		return nil, err
	}

	response := &UserResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		CreatedAt: user.CreatedAt.Format(time.DateTime),
	}

	return response, nil
}

func (service *UserService) Show(userID uuid.UUID) (*UserResponse, error) {
	user := &model.User{}
	if err := service.repository.FindById(userID, user); err != nil {
		helper.Exception(err)
		return nil, err
	}

	return NewUserResponse(user), nil
}

func (service *UserService) Update(userID uuid.UUID, request *UpdateUserRequest) (*UserResponse, error) {
	user := &model.User{}
	if err := service.repository.FindById(userID, user); err != nil {
		helper.Exception(err)
		return nil, helper.NewCustomError(404, "User not found")
	}
	userEmail := &model.User{}
	if err := service.repository.FindByEmail(request.Email, userEmail); err != nil {
		return nil, err
	}
	if userEmail.ID != uuid.Nil && userEmail.ID != userID {
		return nil, helper.NewCustomError(400, "Email already exist")
	}

	user = &model.User{
		Email:     request.Email,
		FirstName: request.FirstName,
		LastName:  request.LastName,
	}

	if err := service.repository.Update(userID, user); err != nil {
		helper.Exception(err)
		return nil, err
	}

	result := NewUserResponse(user)
	return result, nil
}

func (service *UserService) Delete(userID uuid.UUID) error {
	err := service.repository.Delete(userID)
	if err != nil {
		return helper.NewCustomError(404, "User not found")
	}
	return nil
}

func NewUserService() IService {
	return &UserService{
		repository: NewUserRepository(),
		cfg:        config.GetApp(),
	}
}
