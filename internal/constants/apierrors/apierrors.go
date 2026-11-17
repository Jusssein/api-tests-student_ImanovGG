package apierrors

// Коды ошибок из поля error ответа API
const (
	CodeUnauthorized   = "unauthorized"
	CodeInvalidRequest = "invalid_request"
	CodeNotFound       = "not_found"
	CodeForbidden      = "forbidden"
	CodeAlreadyExists  = "already_exists"
)

// Тексты ошибок из поля message ответа API
const (
	MsgAuthHeaderRequired = "Authorization header required"
	MsgInvalidToken       = "Invalid or expired token" //nolint:gosec // текст ошибки API, а не секрет

	MsgTitleRequired        = "title is required"
	MsgTitleTooLongFormat   = "title must not exceed 50 characters provided %d"
	MsgDescriptionRequired  = "description is required"
	MsgDescriptionLength    = "description must be between 1 and 500 characters"
	MsgPriceOutOfRange      = "price must be between 0 and 1000000 inclusive"
	MsgPriceNotNumberFormat = "cannot convert string value %s to float"
	MsgQuantityOutOfRange   = "quantity must be between 1 and 100 inclusive"
	MsgPhotoRequired        = "at least 1 photo is required"
	MsgTooManyPhotos        = "maximum 3 photos allowed"

	MsgAdvertisementNotFound  = "Advertisement not found"
	MsgFavoriteNotFound       = "Favorite entry not found"
	MsgInvalidAdvertisementID = "Invalid advertisement ID"
	MsgInvalidUUID            = "invalid UUID"
	MsgCannotFavoriteOwn      = "Cannot add own advertisement to favorites"
	MsgAlreadyInFavorites     = "Advertisement is already in favorites"

	MsgFieldAdvertisementID = "AdvertisementID"
	MsgRequiredTag          = "'required' tag"
)
