package seed

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	i18nmodels "github.com/robaa12/goorder-backend/internal/modules/i18n/models"
)

type systemTranslationSeed struct {
	Key      string
	En       string
	Ar       string
	Category i18nmodels.TranslationCategory
}

var demoSystemTranslations = []systemTranslationSeed{
	{Key: "auth.login.success", En: "Login successful", Ar: "تم تسجيل الدخول بنجاح", Category: i18nmodels.CategoryAuth},
	{Key: "auth.login.failed", En: "Invalid credentials", Ar: "بيانات اعتماد غير صالحة", Category: i18nmodels.CategoryAuth},
	{Key: "auth.logout.success", En: "Logged out successfully", Ar: "تم تسجيل الخروج بنجاح", Category: i18nmodels.CategoryAuth},
	{Key: "auth.token.expired", En: "Session expired, please login again", Ar: "انتهت الجلسة، يرجى تسجيل الدخول مرة أخرى", Category: i18nmodels.CategoryAuth},
	{Key: "auth.register.success", En: "Account created successfully", Ar: "تم إنشاء الحساب بنجاح", Category: i18nmodels.CategoryAuth},

	{Key: "validation.email.invalid", En: "Invalid email format", Ar: "صيغة البريد الإلكتروني غير صالحة", Category: i18nmodels.CategoryValidation},
	{Key: "validation.password.min", En: "Password must be at least 8 characters", Ar: "يجب أن تكون كلمة المرور 8 أحرف على الأقل", Category: i18nmodels.CategoryValidation},
	{Key: "validation.required", En: "This field is required", Ar: "هذا الحقل مطلوب", Category: i18nmodels.CategoryValidation},
	{Key: "validation.phone.invalid", En: "Invalid phone number", Ar: "رقم هاتف غير صالح", Category: i18nmodels.CategoryValidation},
	{Key: "validation.min", En: "Value is too short", Ar: "القيمة قصيرة جدا", Category: i18nmodels.CategoryValidation},
	{Key: "validation.max", En: "Value is too long", Ar: "القيمة طويلة جدا", Category: i18nmodels.CategoryValidation},

	{Key: "error.server", En: "Internal server error", Ar: "خطأ في الخادم الداخلي", Category: i18nmodels.CategoryError},
	{Key: "error.notfound", En: "Resource not found", Ar: "المورد غير موجود", Category: i18nmodels.CategoryError},
	{Key: "error.unauthorized", En: "Unauthorized access", Ar: "وصول غير مصرح به", Category: i18nmodels.CategoryError},
	{Key: "error.forbidden", En: "Access forbidden", Ar: "الوصول ممنوع", Category: i18nmodels.CategoryError},
	{Key: "error.badrequest", En: "Invalid request", Ar: "طلب غير صالح", Category: i18nmodels.CategoryError},

	{Key: "notification.order.placed", En: "Order placed successfully", Ar: "تم تقديم الطلب بنجاح", Category: i18nmodels.CategoryNotification},
	{Key: "notification.order.confirmed", En: "Order confirmed", Ar: "تم تأكيد الطلب", Category: i18nmodels.CategoryNotification},
	{Key: "notification.order.delivered", En: "Order delivered", Ar: "تم تسليم الطلب", Category: i18nmodels.CategoryNotification},
	{Key: "notification.welcome", En: "Welcome to GoOrder!", Ar: "مرحبا بك في GoOrder!", Category: i18nmodels.CategoryNotification},
}

func SeedSystemTranslations(db *gorm.DB) (int, error) {
	created := 0

	for _, tr := range demoSystemTranslations {
		var existing i18nmodels.Translation
		err := db.Where("key = ?", tr.Key).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, fmt.Errorf("failed checking translation key %s: %w", tr.Key, err)
		}

		entity := i18nmodels.Translation{
			Key:      tr.Key,
			En:       tr.En,
			Ar:       tr.Ar,
			Category: tr.Category,
		}

		if err := db.Create(&entity).Error; err != nil {
			return created, fmt.Errorf("failed creating translation key %s: %w", tr.Key, err)
		}

		created++
	}

	return created, nil
}
