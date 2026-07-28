package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/govikovgleb/subscription_go/internal/models"
	"github.com/govikovgleb/subscription_go/internal/repository"
	"github.com/govikovgleb/subscription_go/internal/service"
)

type SubscriptionHandler struct {
	service service.SubscriptionService
}

func NewSubscriptionHandler(svc service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: svc}
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type ListResponse struct {
	Items []models.Subscription `json:"items"`
	Total int64                 `json:"total"`
	Page  int                   `json:"page"`
	Size  int                   `json:"size"`
}

// Create godoc
// @Summary      Создать подписку
// @Description  Создаёт новую запись о подписке
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription body service.CreateSubscriptionInput true "Данные подписки"
// @Success      201  {object}  models.Subscription
// @Failure      400  {object}  ErrorResponse
// @Router       /api/v1/subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input service.CreateSubscriptionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sub, err := h.service.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	respondJSON(w, http.StatusCreated, sub)
}

// GetByID godoc
// @Summary      Получить подписку
// @Description  Возвращает подписку по ID
// @Tags         subscriptions
// @Produce      json
// @Param        id path string true "ID подписки"
// @Success      200  {object}  models.Subscription
// @Failure      404  {object}  ErrorResponse
// @Router       /api/v1/subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	sub, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "subscription not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	respondJSON(w, http.StatusOK, sub)
}

// List godoc
// @Summary      Список подписок
// @Description  Возвращает список подписок с фильтрами и пагинацией
// @Tags         subscriptions
// @Produce      json
// @Param        user_id query string false "Фильтр по ID пользователя"
// @Param        service_name query string false "Фильтр по названию сервиса"
// @Param        page query int false "Номер страницы" default(1)
// @Param        page_size query int false "Размер страницы" default(20)
// @Success      200  {object}  ListResponse
// @Router       /api/v1/subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	filters := repository.ListFilters{
		UserID:      r.URL.Query().Get("user_id"),
		ServiceName: r.URL.Query().Get("service_name"),
		Page:        parseIntQueryParam(r, "page", 1),
		PageSize:    parseIntQueryParam(r, "page_size", 20),
	}

	subs, total, err := h.service.List(r.Context(), filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	respondJSON(w, http.StatusOK, ListResponse{
		Items: subs,
		Total: total,
		Page:  filters.Page,
		Size:  filters.PageSize,
	})
}

// Update godoc
// @Summary      Обновить подписку
// @Description  Обновляет запись о подписке по ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id path string true "ID подписки"
// @Param        subscription body service.UpdateSubscriptionInput true "Данные для обновления"
// @Success      200  {object}  models.Subscription
// @Failure      400  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Router       /api/v1/subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var input service.UpdateSubscriptionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sub, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "subscription not found")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	respondJSON(w, http.StatusOK, sub)
}

// Delete godoc
// @Summary      Удалить подписку
// @Description  Удаляет запись о подписке по ID
// @Tags         subscriptions
// @Param        id path string true "ID подписки"
// @Success      204
// @Failure      404  {object}  ErrorResponse
// @Router       /api/v1/subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "subscription not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetSummary godoc
// @Summary      Подсчёт суммы подписок
// @Description  Считает суммарную стоимость подписок за период с фильтрацией
// @Tags         subscriptions
// @Produce      json
// @Param        start_date query string true "Дата начала (MM-YYYY)"
// @Param        end_date query string true "Дата окончания (MM-YYYY)"
// @Param        user_id query string false "Фильтр по ID пользователя"
// @Param        service_name query string false "Фильтр по названию сервиса"
// @Success      200  {object}  repository.SummaryResult
// @Failure      400  {object}  ErrorResponse
// @Router       /api/v1/subscriptions/summary [get]
func (h *SubscriptionHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	startStr := r.URL.Query().Get("start_date")
	endStr := r.URL.Query().Get("end_date")

	if startStr == "" || endStr == "" {
		respondError(w, http.StatusBadRequest, "start_date and end_date are required")
		return
	}

	startDate, err := models.ParseMMYYYY(startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid start_date format, expected MM-YYYY")
		return
	}

	endDate, err := models.ParseMMYYYY(endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid end_date format, expected MM-YYYY")
		return
	}

	filters := repository.SummaryFilters{
		UserID:      r.URL.Query().Get("user_id"),
		ServiceName: r.URL.Query().Get("service_name"),
		StartDate:   startDate.Time,
		EndDate:     endDate.Time,
	}

	summary, err := h.service.GetSummary(r.Context(), filters)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	respondJSON(w, http.StatusOK, summary)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}

func parseIntQueryParam(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	intVal, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return intVal
}
