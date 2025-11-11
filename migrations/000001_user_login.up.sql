CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    balance FLOAT64 NOT NULL,
    tasks_completed INT NOT NULL,
    referrals INT NOT NULL,
    user_status INT NOT NULL,
    level INT NOT NULL,
    created_at TIMESTAMP NOT NULL
);

CREATE TABLE token_blacklist (
    token VARCHAR(255) PRIMARY KEY,
    expires_at TIMESTAMP NOT NULL
);

CREATE TABLE leaderboard (
    rank INT PRIMARY KEY,
    user_id INT NOT NULL UNIQUE, 
    username VARCHAR(255) NOT NULL,
    balance FLOAT64 NOT NULL,
    level INT NOT NULL,
    last_updated TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);