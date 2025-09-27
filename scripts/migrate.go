package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var (
	up     = flag.Bool("up", false, "执行数据库迁移")
	down   = flag.Bool("down", false, "回滚数据库迁移")
	status = flag.Bool("status", false, "检查数据库迁移状态")
)

func main() {
	flag.Parse()

	// 获取数据库连接字符串
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL 环境变量未设置")
	}

	// 连接数据库
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	// 测试连接
	if err := db.Ping(); err != nil {
		log.Fatalf("数据库连接测试失败: %v", err)
	}

	// 创建迁移表
	if err := createMigrationsTable(db); err != nil {
		log.Fatalf("创建迁移表失败: %v", err)
	}

	if *up {
		if err := runMigrations(db); err != nil {
			log.Fatalf("执行迁移失败: %v", err)
		}
		fmt.Println("数据库迁移完成")
	} else if *down {
		if err := rollbackMigrations(db); err != nil {
			log.Fatalf("回滚迁移失败: %v", err)
		}
		fmt.Println("数据库回滚完成")
	} else if *status {
		if err := showMigrationStatus(db); err != nil {
			log.Fatalf("检查迁移状态失败: %v", err)
		}
	} else {
		fmt.Println("使用方法:")
		fmt.Println("  -up    执行数据库迁移")
		fmt.Println("  -down  回滚数据库迁移")
		fmt.Println("  -status 检查数据库迁移状态")
	}
}

// createMigrationsTable 创建迁移表
func createMigrationsTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(255) PRIMARY KEY,
		applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	_, err := db.Exec(query)
	return err
}

// runMigrations 执行迁移
func runMigrations(db *sql.DB) error {
	// 定义迁移SQL
	migrations := []struct {
		version string
		query   string
	}{
		{
			version: "001_create_users_table",
			query: `
				CREATE TABLE IF NOT EXISTS users (
					id SERIAL PRIMARY KEY,
					username VARCHAR(50) UNIQUE NOT NULL,
					email VARCHAR(100) UNIQUE NOT NULL,
					password VARCHAR(255) NOT NULL,
					nickname VARCHAR(50),
					avatar VARCHAR(255),
					rating INTEGER DEFAULT 1200,
					level INTEGER DEFAULT 1,
					exp INTEGER DEFAULT 0,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "002_create_problems_table",
			query: `
				CREATE TABLE IF NOT EXISTS problems (
					id SERIAL PRIMARY KEY,
					title VARCHAR(200) NOT NULL,
					description TEXT,
					difficulty INTEGER NOT NULL CHECK (difficulty >= 1 AND difficulty <= 5),
					time_limit INTEGER NOT NULL,
					memory_limit INTEGER NOT NULL,
					test_cases TEXT,
					solution TEXT,
					tags TEXT,
					is_active BOOLEAN DEFAULT true,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "003_create_battles_table",
			query: `
				CREATE TABLE IF NOT EXISTS battles (
					id SERIAL PRIMARY KEY,
					problem_id INTEGER NOT NULL REFERENCES problems(id),
					status VARCHAR(20) NOT NULL DEFAULT 'waiting',
					winner_id INTEGER REFERENCES users(id),
					started_at TIMESTAMP,
					finished_at TIMESTAMP,
					duration INTEGER,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "004_create_battle_submissions_table",
			query: `
				CREATE TABLE IF NOT EXISTS battle_submissions (
					id SERIAL PRIMARY KEY,
					battle_id INTEGER NOT NULL REFERENCES battles(id),
					user_id INTEGER NOT NULL REFERENCES users(id),
					code TEXT NOT NULL,
					language VARCHAR(20) NOT NULL,
					status VARCHAR(20) NOT NULL DEFAULT 'pending',
					score INTEGER,
					runtime INTEGER,
					memory INTEGER,
					error_msg TEXT,
					submitted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "005_create_matches_table",
			query: `
				CREATE TABLE IF NOT EXISTS matches (
					id SERIAL PRIMARY KEY,
					status VARCHAR(20) NOT NULL DEFAULT 'waiting',
					difficulty INTEGER NOT NULL,
					max_users INTEGER NOT NULL DEFAULT 2,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "006_create_match_participants_table",
			query: `
				CREATE TABLE IF NOT EXISTS match_participants (
					id SERIAL PRIMARY KEY,
					match_id INTEGER NOT NULL REFERENCES matches(id),
					user_id INTEGER NOT NULL REFERENCES users(id),
					joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "007_create_reports_table",
			query: `
				CREATE TABLE IF NOT EXISTS reports (
					id SERIAL PRIMARY KEY,
					battle_id INTEGER NOT NULL REFERENCES battles(id),
					title VARCHAR(200) NOT NULL,
					content TEXT,
					analysis TEXT,
					replay_data TEXT,
					view_count INTEGER DEFAULT 0,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "008_create_skill_cards_table",
			query: `
				CREATE TABLE IF NOT EXISTS skill_cards (
					id SERIAL PRIMARY KEY,
					name VARCHAR(100) NOT NULL,
					description TEXT,
					type VARCHAR(50) NOT NULL,
					effect TEXT,
					cost INTEGER NOT NULL,
					rarity INTEGER NOT NULL CHECK (rarity >= 1 AND rarity <= 5),
					is_active BOOLEAN DEFAULT true
				);`,
		},
		{
			version: "009_create_user_skill_cards_table",
			query: `
				CREATE TABLE IF NOT EXISTS user_skill_cards (
					id SERIAL PRIMARY KEY,
					user_id INTEGER NOT NULL REFERENCES users(id),
					skill_card_id INTEGER NOT NULL REFERENCES skill_cards(id),
					quantity INTEGER DEFAULT 1,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "010_create_spectators_table",
			query: `
				CREATE TABLE IF NOT EXISTS spectators (
					id SERIAL PRIMARY KEY,
					battle_id INTEGER NOT NULL REFERENCES battles(id),
					user_id INTEGER NOT NULL REFERENCES users(id),
					joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
		{
			version: "011_create_comments_table",
			query: `
				CREATE TABLE IF NOT EXISTS comments (
					id SERIAL PRIMARY KEY,
					battle_id INTEGER NOT NULL REFERENCES battles(id),
					user_id INTEGER NOT NULL REFERENCES users(id),
					content TEXT NOT NULL,
					timestamp INTEGER NOT NULL,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);`,
		},
	}

	// 执行迁移
	for _, migration := range migrations {
		// 检查是否已执行
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = $1", migration.version).Scan(&count)
		if err != nil {
			return fmt.Errorf("检查迁移状态失败: %v", err)
		}

		if count > 0 {
			fmt.Printf("跳过迁移: %s\n", migration.version)
			continue
		}

		// 执行迁移
		fmt.Printf("执行迁移: %s\n", migration.version)
		_, err = db.Exec(migration.query)
		if err != nil {
			return fmt.Errorf("执行迁移 %s 失败: %v", migration.version, err)
		}

		// 记录迁移
		_, err = db.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", migration.version)
		if err != nil {
			return fmt.Errorf("记录迁移 %s 失败: %v", migration.version, err)
		}
	}

	return nil
}

// rollbackMigrations 回滚迁移
func rollbackMigrations(db *sql.DB) error {
	// 获取已执行的迁移
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version DESC")
	if err != nil {
		return fmt.Errorf("查询迁移记录失败: %v", err)
	}
	defer rows.Close()

	var versions []string
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return fmt.Errorf("扫描迁移版本失败: %v", err)
		}
		versions = append(versions, version)
	}

	if len(versions) == 0 {
		fmt.Println("没有可回滚的迁移")
		return nil
	}

	// 回滚最后一个迁移
	lastVersion := versions[0]
	fmt.Printf("回滚迁移: %s\n", lastVersion)

	// 这里应该根据具体的迁移内容进行回滚
	// 为了安全起见，我们只删除迁移记录
	_, err = db.Exec("DELETE FROM schema_migrations WHERE version = $1", lastVersion)
	if err != nil {
		return fmt.Errorf("删除迁移记录失败: %v", err)
	}

	fmt.Printf("已回滚迁移: %s\n", lastVersion)
	return nil
}

// showMigrationStatus 显示迁移状态
func showMigrationStatus(db *sql.DB) error {
	rows, err := db.Query("SELECT version, applied_at FROM schema_migrations ORDER BY version")
	if err != nil {
		return fmt.Errorf("查询迁移状态失败: %v", err)
	}
	defer rows.Close()

	fmt.Println("迁移状态:")
	fmt.Println("版本\t\t\t\t执行时间")
	fmt.Println("----------------------------------------")

	for rows.Next() {
		var version, appliedAt string
		if err := rows.Scan(&version, &appliedAt); err != nil {
			return fmt.Errorf("扫描迁移状态失败: %v", err)
		}
		fmt.Printf("%s\t%s\n", version, appliedAt)
	}

	return nil
}

