
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    amount DECIMAL(15,2) NOT NULL CHECK (amount >= 0),
    description VARCHAR(500),
    category VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense')),
    date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(date);
CREATE INDEX IF NOT EXISTS idx_transactions_category ON transactions(category);
CREATE INDEX IF NOT EXISTS idx_transactions_type ON transactions(type);
CREATE INDEX IF NOT EXISTS idx_transactions_amount ON transactions(amount);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at);

CREATE INDEX IF NOT EXISTS idx_transactions_date_type ON transactions(date, type);
CREATE INDEX IF NOT EXISTS idx_transactions_category_date ON transactions(category, date);
CREATE INDEX IF NOT EXISTS idx_transactions_type_date ON transactions(type, date);

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

DROP TRIGGER IF EXISTS update_transactions_updated_at ON transactions;
CREATE TRIGGER update_transactions_updated_at 
    BEFORE UPDATE ON transactions 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE VIEW analytics_summary AS
SELECT 
    COUNT(*) as total_count,
    COALESCE(SUM(amount), 0) as total_amount,
    COALESCE(AVG(amount), 0) as average_amount,
    COALESCE(MIN(amount), 0) as min_amount,
    COALESCE(MAX(amount), 0) as max_amount,
    COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0) as median_amount,
    COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0) as percentile_90,
    COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as income_total,
    COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as expense_total,
    COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) - 
    COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as net_amount
FROM transactions;

CREATE OR REPLACE FUNCTION get_analytics_by_date_range(
    p_from_date DATE,
    p_to_date DATE,
    p_category VARCHAR(100) DEFAULT NULL,
    p_type VARCHAR(20) DEFAULT NULL
)
RETURNS TABLE (
    total_count BIGINT,
    total_amount DECIMAL(15,2),
    average_amount DECIMAL(15,2),
    min_amount DECIMAL(15,2),
    max_amount DECIMAL(15,2),
    median_amount DECIMAL(15,2),
    percentile_90 DECIMAL(15,2),
    income_total DECIMAL(15,2),
    expense_total DECIMAL(15,2),
    net_amount DECIMAL(15,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*) as total_count,
        COALESCE(SUM(amount), 0) as total_amount,
        COALESCE(AVG(amount), 0) as average_amount,
        COALESCE(MIN(amount), 0) as min_amount,
        COALESCE(MAX(amount), 0) as max_amount,
        COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0) as median_amount,
        COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0) as percentile_90,
        COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as income_total,
        COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as expense_total,
        COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) - 
        COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as net_amount
    FROM transactions
    WHERE date >= p_from_date 
        AND date <= p_to_date
        AND (p_category IS NULL OR category = p_category)
        AND (p_type IS NULL OR type = p_type);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION get_analytics_grouped(
    p_from_date DATE,
    p_to_date DATE,
    p_group_by VARCHAR(20) DEFAULT 'day',
    p_category VARCHAR(100) DEFAULT NULL,
    p_type VARCHAR(20) DEFAULT NULL
)
RETURNS TABLE (
    period TEXT,
    total_amount DECIMAL(15,2),
    total_count BIGINT,
    average_amount DECIMAL(15,2),
    median_amount DECIMAL(15,2),
    percentile_90 DECIMAL(15,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        CASE 
            WHEN p_group_by = 'day' THEN DATE(t.date)::TEXT
            WHEN p_group_by = 'week' THEN DATE_TRUNC('week', t.date)::TEXT
            WHEN p_group_by = 'month' THEN DATE_TRUNC('month', t.date)::TEXT
            WHEN p_group_by = 'category' THEN t.category
            ELSE DATE(t.date)::TEXT
        END as period,
        COALESCE(SUM(t.amount), 0) as total_amount,
        COUNT(*) as total_count,
        COALESCE(AVG(t.amount), 0) as average_amount,
        COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY t.amount), 0) as median_amount,
        COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY t.amount), 0) as percentile_90
    FROM transactions t
    WHERE t.date >= p_from_date 
        AND t.date <= p_to_date
        AND (p_category IS NULL OR t.category = p_category)
        AND (p_type IS NULL OR t.type = p_type)
    GROUP BY 
        CASE 
            WHEN p_group_by = 'day' THEN DATE(t.date)
            WHEN p_group_by = 'week' THEN DATE_TRUNC('week', t.date)
            WHEN p_group_by = 'month' THEN DATE_TRUNC('month', t.date)
            WHEN p_group_by = 'category' THEN t.category
            ELSE DATE(t.date)
        END
    ORDER BY 
        CASE 
            WHEN p_group_by = 'day' THEN DATE(t.date)
            WHEN p_group_by = 'week' THEN DATE_TRUNC('week', t.date)
            WHEN p_group_by = 'month' THEN DATE_TRUNC('month', t.date)
            WHEN p_group_by = 'category' THEN t.category
            ELSE DATE(t.date)
        END;
END;
$$ LANGUAGE plpgsql;

INSERT INTO transactions (amount, description, category, type, date) VALUES
(1500.00, 'Salary payment', 'Income', 'income', '2024-01-01'),
(200.00, 'Grocery shopping', 'Food', 'expense', '2024-01-02'),
(50.00, 'Coffee', 'Food', 'expense', '2024-01-03'),
(300.00, 'Freelance work', 'Income', 'income', '2024-01-04'),
(100.00, 'Gas bill', 'Utilities', 'expense', '2024-01-05'),
(75.00, 'Restaurant', 'Food', 'expense', '2024-01-06'),
(500.00, 'Consulting', 'Income', 'income', '2024-01-07'),
(25.00, 'Bus ticket', 'Transportation', 'expense', '2024-01-08'),
(1200.00, 'Rent', 'Housing', 'expense', '2024-01-09'),
(100.00, 'Internet bill', 'Utilities', 'expense', '2024-01-10')
ON CONFLICT DO NOTHING;
