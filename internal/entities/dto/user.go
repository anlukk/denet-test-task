package dto

type UserDTO struct {
	ID         int    `json:"id"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Balance    float64    `json:"balance"`
	TasksCompleted int `json:"tasks_completed"`
	Referrals int     `json:"referrals"`
	UserStatus int    `json:"user_status"`
}

type StatusUserResponse struct {
	Status string `json:"status"`
}

type UserStatusResponse struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Balance   float64 `json:"balance"`
	Level     int     `json:"level"`
	TasksCompleted bool `json:"tasks_completed"`
	Referrals int     `json:"referrals"`
	CreatedAt string  `json:"created_at"`
}

type UserResponse struct {
	Token     string `json:"token"`
	ID        int    `json:"id"`
	TokenType string `json:"tokenType"`
}

type UserRequestLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LeaderboardEntry struct {
	Rank     int     `json:"rank"`
	UserID   int64   `json:"user_id"`
	Username string  `json:"username"`
	Balance  float64 `json:"balance"`
	Level    int     `json:"level"`
}

type TaskCompleteRequest struct {
	TaskID int64 `json:"task_id" binding:"required"`
}

type TaskCompleteResponse struct {
	Success      bool    `json:"success"`
	BalanceAdded float64 `json:"balance_added"`
	NewBalance   float64 `json:"new_balance"`
	TaskID       int64   `json:"task_id"`
}

type ReferrerRequest struct {
	ReferrerID int64 `json:"referrer_id" binding:"required"`
}

type ReferrerResponse struct {
	Success    bool   `json:"success"`
	ReferrerID int64  `json:"referrer_id"`
	Message    string `json:"message"`
}