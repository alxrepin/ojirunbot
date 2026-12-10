package usecase

import (
	"context"
	"testing"
	"time"

	"ojirun/internal/context/domain"
)

type countingMeals struct {
	created  int
	gotSince time.Time
	gotLimit int
}

func (c *countingMeals) CreateEntryWithinLimit(_ context.Context, _ string, _, _ int64, _, since time.Time, limits domain.MealLimits) (domain.MealEntry, error) {
	c.gotSince, c.gotLimit = since, limits.PerUserPerDay
	return domain.MealEntry{ID: "m1"}, nil
}

func (c *countingMeals) CountCreatedSince(_ context.Context, _ string, since time.Time) (int, error) {
	c.gotSince = since
	return c.created, nil
}

func TestAddMealDailyLimit(t *testing.T) {
	ctx := context.Background()
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Skip("timezone database unavailable")
	}
	author := AuthorizedAuthor{User: domain.User{ID: "u1"}}

	meals := &countingMeals{created: 9}
	addMeal := NewAddMeal(nil, nil, meals, domain.MealLimits{PerUserPerDay: 10}, loc)
	if reached, err := addMeal.LimitReached(ctx, author); err != nil || reached {
		t.Fatalf("9 of 10 meals: reached=%v err=%v", reached, err)
	}
	since := meals.gotSince.In(loc)
	if since.Hour() != 0 || since.Minute() != 0 || since.Day() != time.Now().In(loc).Day() {
		t.Fatalf("the day must start at local midnight, got %v", since)
	}

	meals.created = 10
	if reached, _ := addMeal.LimitReached(ctx, author); !reached {
		t.Fatal("10 of 10 meals should reach the limit")
	}
	if _, err := addMeal.CreateEntry(ctx, author, AddMealInput{}); err != nil || meals.gotLimit != 10 {
		t.Fatalf("CreateEntry must pass the limit to the repository (limit=%d, err=%v)", meals.gotLimit, err)
	}

	unlimited := NewAddMeal(nil, nil, &countingMeals{created: 1000}, domain.MealLimits{}, loc)
	if reached, _ := unlimited.LimitReached(ctx, author); reached || unlimited.DailyLimit(author) != 0 {
		t.Fatal("a zero limit disables the check")
	}

	custom := 25
	vip := AuthorizedAuthor{User: domain.User{ID: "u2", DailyMealLimit: &custom}}
	meals.created = 10
	if reached, _ := addMeal.LimitReached(ctx, vip); reached || addMeal.DailyLimit(vip) != 25 {
		t.Fatal("a per-user limit must override the global one")
	}
	if _, err := addMeal.CreateEntry(ctx, vip, AddMealInput{}); err != nil || meals.gotLimit != 25 {
		t.Fatalf("CreateEntry must pass the per-user limit (limit=%d, err=%v)", meals.gotLimit, err)
	}

	zero := 0
	free := AuthorizedAuthor{User: domain.User{ID: "u3", DailyMealLimit: &zero}}
	if reached, _ := addMeal.LimitReached(ctx, free); reached {
		t.Fatal("a per-user zero limit disables the check")
	}

	strict := 1
	limited := AuthorizedAuthor{User: domain.User{ID: "u4", DailyMealLimit: &strict}}
	if reached, _ := unlimited.LimitReached(ctx, limited); !reached {
		t.Fatal("a per-user limit applies even when the global limit is off")
	}
}
