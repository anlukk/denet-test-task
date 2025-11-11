package models

type User struct {
	ID         int    
	Username   string 
	Email      string 
	Password   string 
	Balance    float64  
	TasksCompleted bool 
	Referrals int     
	UserStatus int   
}

type Leaderboard struct {
	Rank     int     
	UserID   int64   
	Username string  
	Balance  float64
	Level    int    
}