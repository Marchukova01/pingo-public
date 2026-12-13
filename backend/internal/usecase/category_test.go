package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
)

type testClassifier struct {
	result string
	err    error
}

func (c testClassifier) Classify(context.Context, string) (string, error) { return c.result, c.err }

func TestSubscriptionCategoryClassificationAndOverride(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	service := NewWithEmailAndClassifier(store, nil, "", testClassifier{result: "Развлечения"})
	trial := false
	request := models.CreateSubscriptionRequest{
		UserId: "user_1", SubName: "Deezer", SubCost: 10000, SubCurrency: "RUB",
		SubPeriod: &models.Period{Count: 1, Units: "months"}, SubIsTrial: &trial, SubStartDate: "2026-01-01",
	}
	sub, err := service.CreateSubscription(ctx, request)
	if err != nil || sub.SubCategory != "Развлечения" {
		t.Fatalf("created category=%q err=%v", sub.SubCategory, err)
	}
	manual := "Обучение"
	request.SubCategory = &manual
	manualSub, err := service.CreateSubscription(ctx, request)
	if err != nil || manualSub.SubCategory != manual {
		t.Fatalf("manual category=%q err=%v", manualSub.SubCategory, err)
	}
	invalid := "Неизвестная"
	request.SubCategory = &invalid
	if _, err := service.CreateSubscription(ctx, request); err == nil {
		t.Fatal("unknown category was accepted")
	}
	service.classifier = testClassifier{err: errors.New("unavailable")}
	request.SubCategory = nil
	request.SubName = "Netflix"
	fallback, err := service.CreateSubscription(ctx, request)
	if err != nil || fallback.SubCategory != "Развлечения" {
		t.Fatalf("fallback category=%q err=%v", fallback.SubCategory, err)
	}
	var patch models.PatchSubscriptionRequest
	if err := json.Unmarshal([]byte(`{"subCategory":"Обучение"}`), &patch); err != nil {
		t.Fatal(err)
	}
	updated, err := service.PatchSubscription(ctx, sub.ID, patch)
	if err != nil || updated.SubCategory != "Обучение" {
		t.Fatalf("patched category=%q err=%v", updated.SubCategory, err)
	}
	if err := json.Unmarshal([]byte(`{"subCategory":null}`), &patch); err != nil {
		t.Fatal(err)
	}
	updated, err = service.PatchSubscription(ctx, sub.ID, patch)
	if err != nil || updated.SubCategory != "Развлечения" {
		t.Fatalf("reclassified category=%q err=%v", updated.SubCategory, err)
	}
}
