package usecase

import (
	"context"
	"errors"
	"time"

	"pingo/internal/models"
	"pingo/internal/storage"
)

func applyRequired[T any](target *T, field models.PatchField[T], name string) error {
	if !field.Present {
		return nil
	}
	if field.Value == nil {
		return ValidationError{Message: name + " cannot be null"}
	}
	*target = *field.Value
	return nil
}

func (s *Service) PatchUser(ctx context.Context, id string, patch models.PatchUserRequest) (models.User, error) {
	if !patch.UserName.Present && !patch.UserCurrency.Present && !patch.UserSalary.Present && !patch.UserNotifications.Present {
		return models.User{}, ValidationError{Message: "At least one field is required"}
	}
	if patch.UserNotifications.Present && patch.UserNotifications.Value != nil &&
		!patch.UserName.Present && !patch.UserCurrency.Present && !patch.UserSalary.Present &&
		!patch.UserNotifications.Value.EnableAny.Present && !patch.UserNotifications.Value.EnableDefault.Present &&
		!patch.UserNotifications.Value.DaysInAdvance.Present {
		return models.User{}, ValidationError{Message: "At least one field is required"}
	}
	current, err := s.GetUser(ctx, id)
	if err != nil {
		return models.User{}, err
	}
	notifs := models.NotificationsInput{
		EnableAny:     &current.UserNotifications.EnableAny,
		EnableDefault: &current.UserNotifications.EnableDefault,
		DaysInAdvance: &current.UserNotifications.DaysInAdvance,
	}
	input := models.CreateUserRequest{
		UserName: current.UserName, UserCurrency: current.UserCurrency,
		UserSalary: current.UserSalary, UserNotifications: &notifs,
	}
	if err := applyRequired(&input.UserName, patch.UserName, "User name"); err != nil {
		return models.User{}, err
	}
	if err := applyRequired(&input.UserCurrency, patch.UserCurrency, "Currency"); err != nil {
		return models.User{}, err
	}
	if patch.UserSalary.Present {
		input.UserSalary = patch.UserSalary.Value
	}
	if patch.UserNotifications.Present {
		if patch.UserNotifications.Value == nil {
			return models.User{}, ValidationError{Message: "Notifications cannot be null"}
		}
		change := patch.UserNotifications.Value
		if err := applyRequired(notifs.EnableAny, change.EnableAny, "Notifications enabled"); err != nil {
			return models.User{}, err
		}
		if err := applyRequired(notifs.EnableDefault, change.EnableDefault, "Default notifications"); err != nil {
			return models.User{}, err
		}
		if err := applyRequired(notifs.DaysInAdvance, change.DaysInAdvance, "Notifications days in advance"); err != nil {
			return models.User{}, err
		}
	}
	updated, message := prepareUser(input)
	if message != "" {
		return models.User{}, ValidationError{Message: message}
	}
	updated.ID = current.ID
	updated.CreateDate = current.CreateDate
	updated.UpdateDate = time.Now().UTC().Format(dateLayout)
	updated, found, err := s.store.UpdateUser(ctx, updated)
	if errors.Is(err, storage.ErrUsernameTaken) {
		return models.User{}, ErrUsernameTaken
	}
	if err != nil {
		return models.User{}, err
	}
	if !found {
		return models.User{}, ErrUserNotFound
	}
	return updated, nil
}

func (s *Service) PatchSubscription(ctx context.Context, id string, patch models.PatchSubscriptionRequest) (models.Subscription, error) {
	if !patch.SubName.Present && !patch.SubCategory.Present && !patch.SubDescription.Present && !patch.SubCost.Present &&
		!patch.SubCurrency.Present && !patch.SubPeriod.Present && !patch.SubIsTrial.Present &&
		!patch.SubStartDate.Present && !patch.SubEndDate.Present && !patch.SubAutopayment.Present &&
		!patch.SubPaymentMethod.Present && !patch.SubProductURL.Present && !patch.SubRemainder.Present {
		return models.Subscription{}, ValidationError{Message: "At least one field is required"}
	}
	if patch.SubPeriod.Present && patch.SubPeriod.Value != nil &&
		!patch.SubPeriod.Value.Count.Present && !patch.SubPeriod.Value.Units.Present {
		return models.Subscription{}, ValidationError{Message: "At least one period field is required"}
	}
	if patch.SubPaymentMethod.Present && patch.SubPaymentMethod.Value != nil &&
		!patch.SubPaymentMethod.Value.BankName.Present && !patch.SubPaymentMethod.Value.CardNumber.Present {
		return models.Subscription{}, ValidationError{Message: "At least one payment method field is required"}
	}
	if patch.SubRemainder.Present && patch.SubRemainder.Value != nil &&
		!patch.SubRemainder.Value.On.Present && !patch.SubRemainder.Value.DaysInAdvance.Present {
		return models.Subscription{}, ValidationError{Message: "At least one reminder field is required"}
	}
	current, err := s.GetSubscription(ctx, id)
	if err != nil {
		return models.Subscription{}, err
	}
	if current.ManualActiveUntil != nil && (patch.SubStartDate.Present || patch.SubEndDate.Present || patch.SubPeriod.Present || patch.SubIsTrial.Present || patch.SubAutopayment.Present) {
		return models.Subscription{}, ValidationError{Message: "Schedule cannot be changed after a manual extension"}
	}
	period := current.SubPeriod
	trial := current.SubIsTrial
	autopayment := current.SubAutopayment
	remainder := models.RemainderInput{
		On: &current.SubRemainder.On, DaysInAdvance: &current.SubRemainder.DaysInAdvance,
	}
	endDate := current.SubEndDate
	input := models.CreateSubscriptionRequest{
		UserId:  current.UserId,
		SubName: current.SubName, SubDescription: current.SubDescription,
		SubCost: current.SubCost, SubCurrency: current.SubCurrency,
		SubPeriod: &period, SubIsTrial: &trial, SubStartDate: current.SubStartDate,
		SubEndDate: &endDate, SubAutopayment: &autopayment,
		SubPaymentMethod: current.SubPaymentMethod, SubProductURL: current.SubProductURL,
		SubRemainder: &remainder,
	}
	if err := applyRequired(&input.SubName, patch.SubName, "Subscription name"); err != nil {
		return models.Subscription{}, err
	}
	if patch.SubDescription.Present {
		input.SubDescription = patch.SubDescription.Value
	}
	if err := applyRequired(&input.SubCost, patch.SubCost, "Subscription cost"); err != nil {
		return models.Subscription{}, err
	}
	if err := applyRequired(&input.SubCurrency, patch.SubCurrency, "Currency"); err != nil {
		return models.Subscription{}, err
	}
	if patch.SubPeriod.Present {
		if patch.SubPeriod.Value == nil {
			return models.Subscription{}, ValidationError{Message: "Subscription period cannot be null"}
		}
		if err := applyRequired(&period.Count, patch.SubPeriod.Value.Count, "Period count"); err != nil {
			return models.Subscription{}, err
		}
		if err := applyRequired(&period.Units, patch.SubPeriod.Value.Units, "Period units"); err != nil {
			return models.Subscription{}, err
		}
	}
	if err := applyRequired(&trial, patch.SubIsTrial, "Trial flag"); err != nil {
		return models.Subscription{}, err
	}
	if err := applyRequired(&input.SubStartDate, patch.SubStartDate, "Start date"); err != nil {
		return models.Subscription{}, err
	}
	if patch.SubEndDate.Present {
		input.SubEndDate = patch.SubEndDate.Value
	} else if patch.SubStartDate.Present || patch.SubPeriod.Present {
		input.SubEndDate = nil
	}
	if err := applyRequired(&autopayment, patch.SubAutopayment, "Autopayment flag"); err != nil {
		return models.Subscription{}, err
	}
	if patch.SubPaymentMethod.Present {
		if patch.SubPaymentMethod.Value == nil {
			input.SubPaymentMethod = nil
		} else {
			method := models.PaymentMethod{}
			if input.SubPaymentMethod != nil {
				method = *input.SubPaymentMethod
			}
			if err := applyRequired(&method.BankName, patch.SubPaymentMethod.Value.BankName, "Bank name"); err != nil {
				return models.Subscription{}, err
			}
			if err := applyRequired(&method.CardNumber, patch.SubPaymentMethod.Value.CardNumber, "Card number"); err != nil {
				return models.Subscription{}, err
			}
			input.SubPaymentMethod = &method
		}
	}
	if patch.SubProductURL.Present {
		input.SubProductURL = patch.SubProductURL.Value
	}
	if patch.SubRemainder.Present {
		if patch.SubRemainder.Value == nil {
			return models.Subscription{}, ValidationError{Message: "Reminder cannot be null"}
		}
		if err := applyRequired(remainder.On, patch.SubRemainder.Value.On, "Reminder enabled"); err != nil {
			return models.Subscription{}, err
		}
		if err := applyRequired(remainder.DaysInAdvance, patch.SubRemainder.Value.DaysInAdvance, "Reminder days in advance"); err != nil {
			return models.Subscription{}, err
		}
	}
	updated, message := prepareSubscription(input)
	if message != "" {
		return models.Subscription{}, ValidationError{Message: message}
	}
	updated.SubCategory = current.SubCategory
	if patch.SubCategory.Present || (patch.SubName.Present && updated.SubName != current.SubName) {
		category, err := s.resolveCategory(ctx, updated.SubName, patch.SubCategory.Value)
		if err != nil {
			return models.Subscription{}, err
		}
		updated.SubCategory = category
	}
	updated.ID = current.ID
	updated.CreateDate = current.CreateDate
	updated.UpdateDate = time.Now().UTC().Format(dateLayout)
	updated, found, err := s.store.UpdateSub(ctx, updated)
	if err != nil {
		return models.Subscription{}, err
	}
	if !found {
		return models.Subscription{}, ErrSubscriptionNotFound
	}
	return withNextPaymentDate(updated, time.Now().UTC()), nil
}
