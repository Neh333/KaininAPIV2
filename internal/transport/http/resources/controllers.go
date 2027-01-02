package resources

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/supertokens/supertokens-golang/recipe/emailpassword"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"github.com/supertokens/supertokens-golang/recipe/thirdparty"
	"gorm.io/gorm"
)

type accessLevel uint8

const (
	publicAccess accessLevel = iota
	ownerAccess
	ownerOrAdminAccess
	adminAccess
)

type listInput struct {
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}

type idInput struct {
	ID string `path:"id"`
}

type createInput[D any] struct {
	Body D
}

type updateInput[D any] struct {
	ID   string `path:"id"`
	Body D
}

type itemOutput[D any] struct {
	Body D
}

type listBody[D any] struct {
	Items  []D `json:"items"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type listOutput[D any] struct {
	Body listBody[D]
}

type loginMethodsOutput struct {
	Body []LoginMethodResponse
}

type emptyOutput struct {
	Status int
}

// CurrentUserID returns the application user ID for the request's session.
func CurrentUserID(ctx context.Context, db *gorm.DB) (int64, error) {
	user, err := currentUser(ctx, db)
	return user.UserID, err
}

func currentUser(ctx context.Context, db *gorm.DB) (model.User, error) {
	sessionContainer := session.GetSessionFromRequestContext(ctx)
	if sessionContainer == nil {
		return model.User{}, huma.Error401Unauthorized("Authentication required")
	}

	return EnsureApplicationUser(ctx, db, sessionContainer.GetUserID())
}

// EnsureApplicationUser loads or provisions the store account for a SuperTokens user.
func EnsureApplicationUser(ctx context.Context, db *gorm.DB, supertokensUserID string) (model.User, error) {
	user, err := repositories.NewUserReadRepository(db).
		FindBySuperTokensUserID(ctx, supertokensUserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return provisionApplicationUser(ctx, db, supertokensUserID)
	}
	if err != nil {
		return model.User{}, huma.Error500InternalServerError("Could not load the current user", err)
	}
	return user, nil
}

func provisionApplicationUser(ctx context.Context, db *gorm.DB, supertokensUserID string) (model.User, error) {
	var email, signupMethod string
	emailPasswordUser, err := emailpassword.GetUserByID(supertokensUserID)
	if err != nil {
		return model.User{}, huma.Error502BadGateway("Could not load the authenticated account from SuperTokens", err)
	}
	if emailPasswordUser != nil {
		email = emailPasswordUser.Email
		signupMethod = "emailpassword"
	} else {
		thirdPartyUser, err := thirdparty.GetUserByID(supertokensUserID)
		if err != nil {
			return model.User{}, huma.Error502BadGateway("Could not load the authenticated account from SuperTokens", err)
		}
		if thirdPartyUser == nil {
			return model.User{}, huma.Error403Forbidden("The authenticated SuperTokens user could not be found")
		}
		email = thirdPartyUser.Email
		signupMethod = thirdPartyUser.ThirdParty.ID
	}
	if strings.TrimSpace(email) == "" {
		return model.User{}, huma.Error403Forbidden("An email address is required to create an application account")
	}

	user := model.User{
		Email: email, RoleID: model.UserRoleCustomer, CreatedAt: time.Now().UTC(),
		SignupMethod: signupMethod, SupertokensUserID: supertokensUserID,
	}
	userRepository := repositories.NewUserWriteRepository(db)
	userReadRepository := repositories.NewUserReadRepository(db)
	if err := userRepository.Create(ctx, &user); err != nil {
		if existing, lookupErr := userReadRepository.FindBySuperTokensUserID(ctx, supertokensUserID); lookupErr == nil {
			return existing, nil
		} else if !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
			return model.User{}, huma.Error500InternalServerError("Could not reload the current user", lookupErr)
		}
		return model.User{}, huma.Error409Conflict(
			"Could not create an application account. If this email already belongs to an existing store account, contact support to link it.",
			err,
		)
	}
	return user, nil
}

func authorize(ctx context.Context, db *gorm.DB, level accessLevel) (int64, error) {
	if level == publicAccess {
		return 0, nil
	}
	user, err := currentUser(ctx, db)
	if err != nil {
		return 0, err
	}
	if level == ownerOrAdminAccess && user.RoleID.IsAdmin() {
		return 0, nil
	}
	if level == adminAccess && !user.RoleID.IsAdmin() {
		return 0, huma.Error403Forbidden("Administrator access required")
	}
	return user.UserID, nil
}

func parseInt64ID(value string) (any, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return nil, huma.Error400BadRequest("ID must be a positive integer")
	}
	return id, nil
}

func parseBagItemID(value string) (any, error) {
	bagIDText, variantIDText, ok := strings.Cut(value, "-")
	if !ok {
		return nil, huma.Error400BadRequest("Bag item ID must be in the form bagID-productVariantID")
	}
	bagID, err := strconv.ParseInt(bagIDText, 10, 64)
	if err != nil || bagID < 1 {
		return nil, huma.Error400BadRequest("Bag item ID must include a positive bag ID")
	}
	productVariantID, err := strconv.ParseInt(variantIDText, 10, 64)
	if err != nil || productVariantID < 1 {
		return nil, huma.Error400BadRequest("Bag item ID must include a positive product variant ID")
	}
	return repositories.BagItemKey{BagID: bagID, ProductVariantID: productVariantID}, nil
}

func parseStringID(value string) (any, error) {
	if value == "" {
		return nil, huma.Error400BadRequest("ID is required")
	}
	return value, nil
}

func profileRoutes(api huma.API, db *gorm.DB) {
	huma.Register(api, huma.Operation{
		OperationID: "get-current-user",
		Method:      "GET",
		Path:        "/api/users/me",
		Summary:     "Get the current user's profile",
	}, func(ctx context.Context, _ *struct{}) (*itemOutput[UserResponse], error) {
		user, err := currentUser(ctx, db)
		if err != nil {
			return nil, err
		}
		return &itemOutput[UserResponse]{Body: userResponse(user)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-current-user",
		Method:      "PATCH",
		Path:        "/api/users/me",
		Summary:     "Update the current user's profile",
	}, func(ctx context.Context, input *createInput[UserRequest]) (*itemOutput[UserResponse], error) {
		user, err := currentUser(ctx, db)
		if err != nil {
			return nil, err
		}
		updates := userUpdates(input.Body)
		if len(updates) == 0 {
			return nil, huma.Error400BadRequest("At least one profile field must be provided")
		}
		rowsAffected, err := repositories.NewUserWriteRepository(db).UpdateFieldsScoped(ctx, user.UserID, updates, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update the current user", err)
		}
		if rowsAffected == 0 {
			return nil, huma.Error404NotFound("User not found")
		}
		user, err = repositories.NewUserReadRepository(db).GetByID(ctx, user.UserID)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload the current user", err)
		}
		return &itemOutput[UserResponse]{Body: userResponse(user)}, nil
	})
}

func loginMethodRoutes(api huma.API, repository *repositories.LoginMethodReadRepository) {
	huma.Register(api, huma.Operation{
		OperationID: "list-current-user-login-methods",
		Method:      "GET",
		Path:        "/api/login-methods/me",
		Summary:     "List the current user's sign-in methods",
	}, func(ctx context.Context, _ *struct{}) (*loginMethodsOutput, error) {
		sessionContainer := session.GetSessionFromRequestContext(ctx)
		if sessionContainer == nil {
			return nil, huma.Error401Unauthorized("Authentication required")
		}
		methods, err := repository.FindBySuperTokensUserID(ctx, sessionContainer.GetUserID())
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load the current user's sign-in methods", err)
		}
		responses := make([]LoginMethodResponse, 0, len(methods))
		for _, method := range methods {
			responses = append(responses, loginMethodResponse(method))
		}
		return &loginMethodsOutput{Body: responses}, nil
	})
}
