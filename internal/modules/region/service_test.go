package region

import (
	"context"
	"errors"
	"testing"
)

// Mock Repository

type mockRepository struct {
	provinces         []*Province
	provincesErr      error
	province          *Province
	provinceErr       error
	cities            []*CityResponse
	citiesErr         error
	city              *CityResponse
	cityErr           error
	districts         []*DistrictResponse
	districtsErr      error
	district          *DistrictResponse
	districtErr       error
	subdistricts      []*SubdistrictResponse
	subdistrictsErr   error
	subdistrict       *SubdistrictResponse
	subdistrictErr    error
	postalCodes       []*PostalCodeResponse
	postalCodesErr    error
}

func (m *mockRepository) FindAllProvinces(ctx context.Context, search string) ([]*Province, error) {
	return m.provinces, m.provincesErr
}
func (m *mockRepository) FindProvinceByID(ctx context.Context, id int) (*Province, error) {
	if m.provinceErr != nil {
		return nil, m.provinceErr
	}
	if m.province != nil && m.province.ID == id {
		return m.province, nil
	}
	return nil, ErrProvinceNotFound
}
func (m *mockRepository) FindAllCities(ctx context.Context, search string) ([]*CityResponse, error) {
	return m.cities, m.citiesErr
}
func (m *mockRepository) FindCitiesByProvinceID(ctx context.Context, provinceID int, search string) ([]*CityResponse, error) {
	return m.cities, m.citiesErr
}
func (m *mockRepository) FindCityByID(ctx context.Context, id int) (*CityResponse, error) {
	if m.cityErr != nil {
		return nil, m.cityErr
	}
	if m.city != nil && m.city.ID == id {
		return m.city, nil
	}
	return nil, ErrCityNotFound
}
func (m *mockRepository) FindDistrictsByCityID(ctx context.Context, cityID int, search string) ([]*DistrictResponse, error) {
	return m.districts, m.districtsErr
}
func (m *mockRepository) FindDistrictByID(ctx context.Context, id int) (*DistrictResponse, error) {
	if m.districtErr != nil {
		return nil, m.districtErr
	}
	if m.district != nil && m.district.ID == id {
		return m.district, nil
	}
	return nil, ErrDistrictNotFound
}
func (m *mockRepository) FindSubdistrictsByDistrictID(ctx context.Context, districtID int, search string) ([]*SubdistrictResponse, error) {
	return m.subdistricts, m.subdistrictsErr
}
func (m *mockRepository) FindSubdistrictByID(ctx context.Context, id int) (*SubdistrictResponse, error) {
	if m.subdistrictErr != nil {
		return nil, m.subdistrictErr
	}
	if m.subdistrict != nil && m.subdistrict.ID == id {
		return m.subdistrict, nil
	}
	return nil, ErrSubdistrictNotFound
}
func (m *mockRepository) FindPostalCodesBySubdistrictID(ctx context.Context, subdistrictID int) ([]*PostalCodeResponse, error) {
	return m.postalCodes, m.postalCodesErr
}
func (m *mockRepository) SearchByPostalCode(ctx context.Context, postalCode string) ([]*PostalCodeResponse, error) {
	return m.postalCodes, m.postalCodesErr
}

// Tests

func TestGetAllProvinces_Success(t *testing.T) {
	p := &Province{ID: 31, Name: "DKI Jakarta"}
	svc := NewService(&mockRepository{provinces: []*Province{p}})

	res, err := svc.GetAllProvinces(context.Background(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 || res[0].Name != "DKI Jakarta" {
		t.Errorf("expected DKI Jakarta, got %v", res)
	}
}

func TestGetAllProvinces_Empty(t *testing.T) {
	svc := NewService(&mockRepository{provinces: nil})

	res, err := svc.GetAllProvinces(context.Background(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil || len(res) != 0 {
		t.Errorf("expected empty non-nil slice, got %v", res)
	}
}

func TestGetProvinceByID_NotFound(t *testing.T) {
	svc := NewService(&mockRepository{provinceErr: ErrProvinceNotFound})

	_, err := svc.GetProvinceByID(context.Background(), 999)
	if !errors.Is(err, ErrProvinceNotFound) {
		t.Errorf("expected ErrProvinceNotFound, got %v", err)
	}
}

func TestGetCityByID_Success(t *testing.T) {
	city := &CityResponse{ID: 3171, Name: "KOTA ADM. JAKARTA SELATAN"}
	svc := NewService(&mockRepository{city: city})

	res, err := svc.GetCityByID(context.Background(), 3171)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Name != "KOTA ADM. JAKARTA SELATAN" {
		t.Errorf("expected Jakarta Selatan, got %q", res.Name)
	}
}

func TestSearchByPostalCode_Invalid(t *testing.T) {
	svc := NewService(&mockRepository{postalCodesErr: ErrInvalidPostalCode})

	_, err := svc.SearchByPostalCode(context.Background(), "12")
	if !errors.Is(err, ErrInvalidPostalCode) {
		t.Errorf("expected ErrInvalidPostalCode, got %v", err)
	}
}
