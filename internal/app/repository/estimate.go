package repository

import (
	"Wi-Fi-router-bandwidth-backend/internal/app/domain"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type BandwidthAdded struct{
	Address string 
	Status string
}

type CreatorBandwidthAdded struct{
	CreatedAt time.Time
	Status string
	CreatorID uint
}

type EstimateFilterOptions struct {
	Status   string
	CreatedAt *time.Time
}

type ModerateEstimateInput struct {
	Status string 
}

const (
	SimultaneousUseCoeff = 0.7 
)

var loadTypeWeights = map[domain.LoadType]float64{
	domain.LoadTypeLow:    5.0,  
	domain.LoadTypeMedium: 15.0, 
	domain.LoadTypeHigh:   25.0, 
}

type CalculationResult struct {
	TotalCost            float64
	RecommendedBandwidth float64
}

func (r* Repository) GetDraftEstimate(userID uint) (domain.BandwidthEstimate, error) {
	var estimate domain.BandwidthEstimate
	err := r.db.Preload("Bandwidthconnections").Where("creator_id = ?", userID).First(&estimate).Error
	if err != nil {
		return domain.BandwidthEstimate{}, err
	}
	return estimate, err
}

func (r *Repository) PutEstimate(id uint, inp BandwidthAdded) error{
	updatedData := make(map[string]interface{})
	if inp.Address != "" {
		updatedData["Address"] = inp.Address
	}
	if inp.Status != "" {
		updatedData["Status"] = inp.Status
	}
	
	if len(updatedData) == 0{
		return nil
	}

	result := r.db.Model(&domain.BandwidthEstimate{}).Where("id = ?", id).Updates(updatedData)
	if result.Error != nil {
		fmt.Println("Ошибка при обновлнеии")
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("Заявка с ID %d не найден", id) 
	}

	return nil
}

func (r* Repository) GetFieldEstimate(userID uint) (*domain.BandwidthEstimate, error) {
	var estimate domain.BandwidthEstimate
	err := r.db.Preload("Bandwidthconnections").Where("creator_id = ?", userID).First(&estimate).Error
	if err != nil {
		return nil, err
	}

	return &estimate ,err
}

func (r *Repository) GetFilteredEstimates(filters EstimateFilterOptions) ([]domain.BandwidthEstimate, error) {
	var estimates []domain.BandwidthEstimate
	query := r.db.Model(&domain.BandwidthEstimate{})

	query = query.Joins("JOIN users ON users.id = bandwidth_estimates.creator_id")
	query = query.Where("users.is_moderator = ?", false)
	query = query.Where("bandwidth_estimates.status <> ?", "draft")
	query = query.Where("bandwidth_estimates.status <> ?", "deleted")

	if filters.Status != "" {
		query = query.Where("bandwidth_estimates.status = ?", filters.Status)
	}
	if filters.CreatedAt != nil {
		query = query.Where("bandwidth_estimates.created_at >= ?", *filters.CreatedAt)
	}

	err := query.Order("bandwidth_estimates.created_at DESC").Find(&estimates).Error
	if err != nil {
		return nil, err
	}

	return estimates, nil
}

func (r *Repository) PutCreatorEstimate(id uint, inp CreatorBandwidthAdded) error{
	updatedData := make(map[string]interface{})
	nullTime := new(time.Time)
	if inp.Status == "" {
		return fmt.Errorf("поле 'Status' является обязательным и не может быть пустым")
	}
	if inp.CreatedAt == *nullTime {
		return fmt.Errorf("поле 'CreatedAt' является обязательным и не может быть пустым")
	}
	if inp.CreatorID == 0 {
		return fmt.Errorf("поле 'Creator' является обязательным и не может быть пустым")
	}
	if inp.CreatedAt != *nullTime {
		updatedData["CreatedAt"] = inp.CreatedAt
	}
	if inp.Status != "" {
		updatedData["Status"] = inp.Status
	}
	if inp.CreatorID != 0 {
		updatedData["CreatorID"] = 1
	}
	
	if len(updatedData) == 0{
		return nil
	}

	result := r.db.Model(&domain.BandwidthEstimate{}).Where("id = ?", id).Updates(updatedData)
	if result.Error != nil {
		fmt.Println("Ошибка при обновлнеии")
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("Заявка с ID %d не найден", id) 
	}

	return nil
}

func (r *Repository) ModerateEstimate(estimateID, moderatorID uint, newStatus string) (error) {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var estimate domain.BandwidthEstimate

		err := tx.Preload("Bandwidthconnections.Connection").First(&estimate, estimateID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("заявка с ID %d не найдена", estimateID)
			}
			return err
		}

		if estimate.Status == "draft" {
			return errors.New("нельзя модерировать заявку в статусе 'черновик'")
		}
		if estimate.Status == "completed" || estimate.Status == "rejected" {
			return errors.New("эта заявка уже была обработана")
		}

		updates := map[string]interface{}{
			"status":       newStatus,
			"moderator_id": moderatorID,
		}

		if newStatus == "completed" {
			totalCost, err := calculateEstimateDetails(estimate.Bandwidthconnections)
			if err != nil {
				return fmt.Errorf("ошибка при расчете стоимости: %w", err)
			}
			// updates["total_cost"] = totalCost.TotalCost
			updates["total_bandwidth"] = totalCost.RecommendedBandwidth
		}

		result := tx.Model(&estimate).Updates(updates)
		if result.Error != nil {
			return result.Error
		}

		// Вызов асинхронного сервиса для расчета пропускной способности
		// Вызываем после изменения статуса на "completed" или можно на "formed"
		if newStatus == "completed" || newStatus == "formed" {
			// Вызов происходит асинхронно, ошибки логируем но не прерываем транзакцию
			go func() {
				if err := callAsyncService(estimateID, estimate.Bandwidthconnections); err != nil {
					logrus.Errorf("Ошибка при вызове асинхронного сервиса для заявки %d: %v", estimateID, err)
				}
			}()
		}

		return nil
	})
}

func calculateEstimateDetails(connections []domain.Bandwidthconnections) (*CalculationResult, error) {
	if len(connections) == 0 {
		return nil, errors.New("нельзя завершить заявку без услуг")
	}

	var totalCost float64 = 0
	var totalBandwidthRequirement float64 = 0 

	for _, conn := range connections {
		if conn.Connection.ID == 0 {
			return nil, fmt.Errorf("детали для услуги %d не были загружены", conn.ConnectWifiPackagesID)
		}

		totalCost += conn.Connection.Price * float64(conn.DeviceCount)

		weight, ok := loadTypeWeights[conn.Connection.LoadType]
		if !ok {
			continue
		}
		
		totalBandwidthRequirement += float64(conn.DeviceCount) * weight
	}

	recommendedBandwidth := totalBandwidthRequirement * SimultaneousUseCoeff

	result := &CalculationResult{
		TotalCost:            totalCost,
		RecommendedBandwidth: recommendedBandwidth,
	}

	return result, nil
}

func (r *Repository) DeleteEstimate(estimateID uint) error {
	result := r.db.Delete(&domain.BandwidthEstimate{}, estimateID)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// AsyncResultInput структура для получения результата от асинхронного сервиса
type AsyncResultInput struct {
	EstimateID       uint    `json:"estimate_id" binding:"required"`
	TotalBandwidth   float64 `json:"total_bandwidth" binding:"required"`
	ProcessingStatus string  `json:"processing_status" binding:"required"`
}

// ConnectionData данные о подключении для асинхронного сервиса
type ConnectionData struct {
	DeviceCount int `json:"device_count"`
	LoadType    int `json:"load_type"`
}

// ProcessBandwidthRequest запрос на обработку расчета пропускной способности
type ProcessBandwidthRequest struct {
	EstimateID  uint             `json:"estimate_id"`
	Connections []ConnectionData `json:"connections"`
}

// callAsyncService вызывает Django сервис для асинхронной обработки расчета
func callAsyncService(estimateID uint, connections []domain.Bandwidthconnections) error {
	asyncServiceURL := os.Getenv("ASYNC_SERVICE_URL")
	if asyncServiceURL == "" {
		asyncServiceURL = "http://localhost:8000"
	}

	// Подготовка данных для отправки
	connData := make([]ConnectionData, 0, len(connections))
	for _, conn := range connections {
		connData = append(connData, ConnectionData{
			DeviceCount: conn.DeviceCount,
			LoadType:    int(conn.Connection.LoadType),
		})
	}

	request := ProcessBandwidthRequest{
		EstimateID:  estimateID,
		Connections: connData,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("ошибка сериализации запроса: %w", err)
	}

	url := fmt.Sprintf("%s/api/process-bandwidth/", asyncServiceURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("ошибка создания запроса: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	logrus.Infof("Отправка запроса в асинхронный сервис для заявки %d с %d подключениями", estimateID, len(connections))

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ошибка отправки запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("неожиданный статус код от асинхронного сервиса: %d", resp.StatusCode)
	}

	logrus.Infof("Асинхронная обработка запущена для заявки %d", estimateID)

	return nil
}


// UpdateAsyncResult обновляет результат асинхронной обработки заявки
func (r *Repository) UpdateAsyncResult(input AsyncResultInput) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var estimate domain.BandwidthEstimate

		err := tx.First(&estimate, input.EstimateID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("заявка с ID %d не найдена", input.EstimateID)
			}
			return err
		}

		// Проверяем, что заявка находится в подходящем статусе
		if estimate.Status != "completed" && estimate.Status != "formed" {
			return fmt.Errorf("заявка должна быть в статусе 'formed' или 'completed'")
		}

		updates := map[string]interface{}{
			"total_bandwidth": input.TotalBandwidth,
		}

		result := tx.Model(&estimate).Updates(updates)
		if result.Error != nil {
			return result.Error
		}

		return nil
	})
}

// TriggerAsyncProcessing запускает асинхронную обработку заявки вручную
func (r *Repository) TriggerAsyncProcessing(estimateID uint) error {
	var estimate domain.BandwidthEstimate

	err := r.db.Preload("Bandwidthconnections.Connection").First(&estimate, estimateID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("заявка с ID %d не найдена", estimateID)
		}
		return err
	}

	// Проверяем, что заявка находится в подходящем статусе
	if estimate.Status == "draft" || estimate.Status == "deleted" {
		return fmt.Errorf("нельзя обработать заявку в статусе '%s'", estimate.Status)
	}

	// Вызов асинхронного сервиса
	if err := callAsyncService(estimateID, estimate.Bandwidthconnections); err != nil {
		return fmt.Errorf("ошибка при вызове асинхронного сервиса: %w", err)
	}

	return nil
}