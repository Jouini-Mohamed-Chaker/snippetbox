CREATE TABLE IF NOT EXISTS snippets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title VARCHAR(100) NOT NULL,
    content TEXT NOT NULL,
    created DATETIME NOT NULL,
    expires DATETIME NOT NULL
);

CREATE TABLE sessions (
    token CHAR(43) PRIMARY KEY,
    data BLOB NOT NULL,
    expiry TIMESTAMP(6) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_snippets_expires ON snippets(expires);
CREATE INDEX sessions_expiry_idx ON sessions (expiry);

-- Insert 10 sample snippets
INSERT INTO snippets (title, content, created, expires) VALUES
('First Snippet', 'This is the content of the first snippet. It contains some example text.', datetime('now', '-10 days'), datetime('now', '+20 days')),
('Python Quick Tip', 'Use list comprehensions for cleaner code:\nresult = [x**2 for x in range(10)]', datetime('now', '-9 days'), datetime('now', '+21 days')),
('SQL Query Example', 'SELECT * FROM users WHERE created_at > datetime(''now'', ''-7 days'');', datetime('now', '-8 days'), datetime('now', '+22 days')),
('Go Error Handling', 'Always check errors:\nif err != nil {\n    return err\n}', datetime('now', '-7 days'), datetime('now', '+23 days')),
('JavaScript Promise', 'async function fetchData() {\n    const response = await fetch(url);\n    return response.json();\n}', datetime('now', '-6 days'), datetime('now', '+24 days')),
('Docker Command', 'Build and run a container:\ndocker build -t myapp .\ndocker run -p 8080:8080 myapp', datetime('now', '-5 days'), datetime('now', '+25 days')),
('Git Workflow', 'Feature branch workflow:\ngit checkout -b feature/new-feature\ngit add .\ngit commit -m "Add feature"\ngit push origin feature/new-feature', datetime('now', '-4 days'), datetime('now', '+26 days')),
('CSS Flexbox', '.container {\n    display: flex;\n    justify-content: center;\n    align-items: center;\n}', datetime('now', '-3 days'), datetime('now', '+27 days')),
('React Hook', 'const [count, setCount] = useState(0);\n\nuseEffect(() => {\n    document.title = `Count: ${count}`;\n}, [count]);', datetime('now', '-2 days'), datetime('now', '+28 days')),
('Bash Script', '#!/bin/bash\nfor file in *.txt; do\n    echo "Processing $file"\n    cat "$file"\ndone', datetime('now', '-1 days'), datetime('now', '+29 days'));