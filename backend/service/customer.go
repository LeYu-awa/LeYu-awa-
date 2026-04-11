package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/utils"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
)

var (
	ErrCustomerNameRequired = errors.New("customer name is required")
	ErrCustomerCodeExists   = errors.New("customer code already exists")
)

type CustomerService struct {
	repo *repository.CustomerRepository
}

func NewCustomerService(repo *repository.CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

type CreateCustomerInput struct {
	CustomerName  string `json:"customer_name" binding:"required"`
	Name          string `json:"name"`
	CustomerCode  string `json:"customer_code"`
	Code          string `json:"code"`
	ContactPerson string `json:"contact_person"`
	Contact       string `json:"contact"`
	ContactPhone  string `json:"contact_phone"`
	Phone         string `json:"phone"`
	IsImport      bool   `json:"is_import"`
	Source        string `json:"source"`
}

type UpdateCustomerInput struct {
	CustomerName  string `json:"customer_name"`
	Name          string `json:"name"`
	CustomerCode  string `json:"customer_code"`
	Code          string `json:"code"`
	ContactPerson string `json:"contact_person"`
	Contact       string `json:"contact"`
	ContactPhone  string `json:"contact_phone"`
	Phone         string `json:"phone"`
	IsImport      bool   `json:"is_import"`
	Source        string `json:"source"`
}

func (s *CustomerService) ListCustomers(page, pageSize int, keyword string) ([]models.Customer, int64, error) {
	return s.repo.FindAll(page, pageSize, keyword)
}

func (s *CustomerService) GetCustomerByID(id uint) (*models.Customer, error) {
	return s.repo.FindByID(id)
}

func (s *CustomerService) GetCustomerByName(name string) (*models.Customer, error) {
	return s.repo.FindByName(strings.TrimSpace(name))
}

func (s *CustomerService) GetCustomerByIDString(idStr string) (*models.Customer, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	return s.repo.FindByID(uint(id))
}

func (s *CustomerService) CreateCustomer(input CreateCustomerInput) (*models.Customer, error) {
	customerName := pickFirstNonEmpty(input.CustomerName, input.Name)
	if customerName == "" {
		return nil, ErrCustomerNameRequired
	}
	providedCode := normalizeCustomerCode(pickFirstNonEmpty(input.CustomerCode, input.Code))
	contactPerson := pickFirstNonEmpty(input.ContactPerson, input.Contact)
	contactPhone := pickFirstNonEmpty(input.ContactPhone, input.Phone)
	isImport := input.IsImport || strings.EqualFold(strings.TrimSpace(input.Source), "import")

	customer := &models.Customer{
		CustomerName:  customerName,
		ContactPerson: contactPerson,
		ContactPhone:  contactPhone,
	}

	if isImport && providedCode != "" {
		exists, err := s.repo.ExistsByCode(providedCode, 0)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrCustomerCodeExists
		}
		customer.CustomerCode = providedCode
		err = s.repo.Create(customer)
		return customer, err
	}

	var createErr error
	for i := 0; i < 3; i++ {
		nextCode, err := s.generateNextCustomerCode(customerName)
		if err != nil {
			return nil, err
		}
		customer.CustomerCode = nextCode
		createErr = s.repo.Create(customer)
		if createErr == nil {
			return customer, nil
		}
		if !isDuplicateCustomerCodeError(createErr) {
			return nil, createErr
		}
		customer.CustomerID = 0
	}
	if createErr != nil && isDuplicateCustomerCodeError(createErr) {
		return nil, ErrCustomerCodeExists
	}
	return nil, createErr
}

func (s *CustomerService) generateNextCustomerCode(customerName string) (string, error) {
	codes, err := s.repo.ListAllCodes()
	if err != nil {
		return "", err
	}
	regionCode := extractRegionCode(customerName)
	aliasCode := extractAliasCode(customerName)
	seq := nextGlobalSequence(codes)
	return fmt.Sprintf("%s%s%03d", regionCode, aliasCode, seq), nil
}

func (s *CustomerService) UpdateCustomer(id uint, input UpdateCustomerInput) (*models.Customer, error) {
	customer, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	name := pickFirstNonEmpty(input.CustomerName, input.Name)
	contact := pickFirstNonEmpty(input.ContactPerson, input.Contact)
	phone := pickFirstNonEmpty(input.ContactPhone, input.Phone)
	providedCode := normalizeCustomerCode(pickFirstNonEmpty(input.CustomerCode, input.Code))
	isImport := input.IsImport || strings.EqualFold(strings.TrimSpace(input.Source), "import")

	if name != "" {
		customer.CustomerName = name
	}
	if contact != "" {
		customer.ContactPerson = contact
	}
	if phone != "" {
		customer.ContactPhone = phone
	}
	if isImport && providedCode != "" && providedCode != customer.CustomerCode {
		exists, existsErr := s.repo.ExistsByCode(providedCode, customer.CustomerID)
		if existsErr != nil {
			return nil, existsErr
		}
		if exists {
			return nil, ErrCustomerCodeExists
		}
		customer.CustomerCode = providedCode
	}

	err = s.repo.Update(customer)
	return customer, err
}

func (s *CustomerService) UpdateCustomerString(idStr string, input UpdateCustomerInput) (*models.Customer, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	return s.UpdateCustomer(uint(id), input)
}

func (s *CustomerService) DeleteCustomer(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.Delete(uint(id))
}

func pickFirstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func normalizeCustomerCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func isDuplicateCustomerCodeError(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqlDriver.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == 1062
	}
	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "duplicate") && strings.Contains(errMsg, "customer_code")
}

func nextGlobalSequence(codes []string) int64 {
	re := regexp.MustCompile(`(\d+)$`)
	var maxSeq int64
	for _, code := range codes {
		matches := re.FindStringSubmatch(strings.TrimSpace(code))
		if len(matches) < 2 {
			continue
		}
		seq, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil {
			continue
		}
		if seq > maxSeq {
			maxSeq = seq
		}
	}
	return maxSeq + 1
}

func extractRegionCode(customerName string) string {
	name := strings.TrimSpace(customerName)
	for _, token := range parenthesisTokens(name) {
		if code, ok := cityCodeByName[token]; ok {
			return code
		}
	}
	for cityName, code := range cityCodeByName {
		if strings.HasPrefix(name, cityName) {
			return code
		}
	}
	for cityName, code := range cityCodeByName {
		if strings.Contains(name, cityName) {
			return code
		}
	}
	return "QT"
}

func extractAliasCode(customerName string) string {
	cleanedName := strings.TrimSpace(customerName)
	for keyword, alias := range customerAliasDict {
		if strings.Contains(cleanedName, keyword) {
			return alias
		}
	}

	cleanedName = stripBracketContent(cleanedName)
	for cityName := range cityCodeByName {
		cleanedName = strings.ReplaceAll(cleanedName, cityName, "")
	}
	for _, word := range companySuffixWords {
		cleanedName = strings.ReplaceAll(cleanedName, word, "")
	}
	letters := utils.GetFirstLetter(cleanedName)
	letters = strings.ToUpper(strings.TrimSpace(letters))
	if len(letters) >= 3 {
		return letters[:3]
	}
	if len(letters) == 2 {
		return letters + "X"
	}
	if len(letters) == 1 {
		return letters + "XX"
	}
	return "KHX"
}

func parenthesisTokens(value string) []string {
	re := regexp.MustCompile(`[（\(]([^（）\(\)]+)[）\)]`)
	matches := re.FindAllStringSubmatch(value, -1)
	result := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		token := strings.TrimSpace(match[1])
		if token != "" {
			result = append(result, token)
		}
	}
	return result
}

func stripBracketContent(value string) string {
	re := regexp.MustCompile(`[（\(][^（）\(\)]*[）\)]`)
	return re.ReplaceAllString(value, "")
}

var cityCodeByName = map[string]string{
	"深圳": "SZ",
	"东莞": "DG",
	"鹤壁": "HB",
	"广州": "GZ",
	"上海": "SH",
	"北京": "BJ",
	"苏州": "SU",
	"无锡": "WX",
	"天津": "TJ",
	"重庆": "CQ",
}

var customerAliasDict = map[string]string{
	"鑫振华": "XZH",
	"志鹏":  "ZHB",
	"奕轩":  "YXB",
}

var companySuffixWords = []string{
	"股份有限公司",
	"有限责任公司",
	"有限公司",
	"集团",
	"公司",
	"科技",
	"光电",
	"电子",
	"实业",
	"制造",
	"工业",
}
