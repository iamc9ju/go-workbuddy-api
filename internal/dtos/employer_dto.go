package dtos

type RegisterEmployerRequest struct {
	// Company Info
	CompanyName       string  `json:"company_name" binding:"required"`
	CompanyWebsiteURL *string `json:"company_website_url"`
	IndustryType      string  `json:"company_industry_type"`
	CompanySize       *string `json:"company_size"`

	CompanyCity     *string `json:"company_city"`
	CompanyProvince *string `json:"company_province"`
	CompanyCountry  string  `json:"company_country"`

	// Employer Info
	Position   string `json:"position" binding:"required"`
	Department string `json:"department"` //เเผนก
}

type EmployerProfileResponse struct {
	EmployerProfileID string `json:"employer_profile_id"`
	UserID            string `json:"user_id"`
	CompanyID         string `json:"company_id"`
	// เอาเฉพาะ field ที่อยากให้ Frontend เห็น ไม่ต้องเอา User struct มาทั้งก้อน
	Company struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"company"`
	Position   string `json:"position"`
	Department string `json:"department"`
	// ... field อื่นๆ ที่ต้องการ
}
