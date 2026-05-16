let currentProblemId = null;

document.addEventListener('DOMContentLoaded', () => {
    loadProblems();
    loadSubmissions();
    loadRanking();
    setupNavigation();
});

function setupNavigation() {
    const navBtns = document.querySelectorAll('.nav-btn');
    navBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            navBtns.forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            
            const page = btn.dataset.page;
            document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
            document.getElementById(page + '-page').classList.add('active');
            
            if (page === 'submissions') loadSubmissions();
            if (page === 'ranking') loadRanking();
        });
    });
}

async function loadProblems() {
    try {
        const response = await fetch('/api/problems');
        const problems = await response.json();
        
        const tbody = document.getElementById('problems-list');
        tbody.innerHTML = problems.map(p => `
            <tr>
                <td>${p.id}</td>
                <td><span class="problem-link" onclick="showProblem(${p.id})">${p.title}</span></td>
                <td>${p.time_limit}s</td>
                <td>${p.memory_limit}MB</td>
                <td><button class="view-code-btn" onclick="showProblem(${p.id})">解题</button></td>
            </tr>
        `).join('');
    } catch (error) {
        console.error('加载题目失败:', error);
    }
}

async function showProblem(id) {
    currentProblemId = id;
    
    try {
        const response = await fetch(`/api/problems/${id}`);
        const problem = await response.json();
        
        document.getElementById('problem-detail').innerHTML = `
            <h2>${problem.title}</h2>
            <h3>题目描述</h3>
            <p>${problem.description}</p>
            <h3>输入格式</h3>
            <p>${problem.input_format}</p>
            <h3>输出格式</h3>
            <p>${problem.output_format}</p>
            <h3>样例输入</h3>
            <pre>${escapeHtml(problem.sample_input)}</pre>
            <h3>样例输出</h3>
            <pre>${escapeHtml(problem.sample_output)}</pre>
            <p><strong>时间限制:</strong> ${problem.time_limit}s</p>
            <p><strong>内存限制:</strong> ${problem.memory_limit}MB</p>
        `;
        
        document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
        document.getElementById('problem-detail-page').classList.add('active');
        document.getElementById('judge-result').style.display = 'none';
        document.getElementById('code-editor').value = '';
    } catch (error) {
        console.error('加载题目详情失败:', error);
    }
}

function showProblems() {
    document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
    document.getElementById('problems-page').classList.add('active');
    document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
    document.querySelector('.nav-btn[data-page="problems"]').classList.add('active');
}

async function submitCode() {
    const code = document.getElementById('code-editor').value;
    if (!code.trim()) {
        alert('请输入代码!');
        return;
    }
    
    const resultDiv = document.getElementById('judge-result');
    resultDiv.className = '';
    resultDiv.textContent = '判题中...';
    resultDiv.style.display = 'block';
    resultDiv.style.background = '#e2e8f0';
    resultDiv.style.color = '#333';
    
    try {
        const response = await fetch('/api/submit', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                problem_id: currentProblemId,
                code: code
            })
        });
        
        const result = await response.json();
        
        const statusMessages = {
            'AC': 'Accepted - 通过所有测试用例!',
            'WA': 'Wrong Answer - 答案错误',
            'TLE': 'Time Limit Exceeded - 运行超时',
            'RE': 'Runtime Error - 运行时错误',
            'CE': 'Compile Error - 编译错误'
        };
        
        resultDiv.className = result.status;
        resultDiv.innerHTML = `
            <strong>${statusMessages[result.status] || result.status}</strong><br>
            耗时: ${result.time_used}ms
        `;
    } catch (error) {
        resultDiv.className = '';
        resultDiv.textContent = '提交失败: ' + error.message;
        resultDiv.style.display = 'block';
        resultDiv.style.background = '#f8d7da';
        resultDiv.style.color = '#721c24';
    }
}

async function loadSubmissions() {
    try {
        const response = await fetch('/api/submissions');
        const submissions = await response.json();
        
        const container = document.getElementById('submissions-list');
        
        if (!submissions || submissions.length === 0) {
            container.innerHTML = '<p style="text-align: center; color: #666; padding: 40px;">暂无提交记录</p>';
            return;
        }
        
        container.innerHTML = submissions.map(s => `
            <div class="submission-item">
                <div class="submission-info">
                    <div class="submission-title">${s.problem_title}</div>
                    <div class="submission-meta">
                        #${s.id} | 提交时间: ${formatDate(s.submitted_at)} | 耗时: ${s.time_used}ms
                    </div>
                </div>
                <div style="display: flex; align-items: center;">
                    ${s.judge_cases && Array.isArray(s.judge_cases) && s.judge_cases.length > 0 ? `
                        <div class="case-dots">
                            ${s.judge_cases.map((jc, idx) => `
                                <span class="case-dot ${jc.status}" title="测试用例 ${idx + 1}: ${jc.status}" onclick="showCaseDetail('${escapeHtml(jc.actual_output)}')">${idx + 1}</span>
                            `).join('')}
                        </div>
                    ` : ''}
                    <span class="submission-status status-${s.status}" style="margin-left: 10px;">${s.status}</span>
                    <button class="view-code-btn" onclick="showCode('${escapeHtml(s.code)}')">查看代码</button>
                </div>
            </div>
        `).join('');
    } catch (error) {
        console.error('加载提交记录失败:', error);
    }
}

function showCaseDetail(actualOutput) {
    alert('实际输出:\n' + actualOutput);
}

async function loadRanking() {
    try {
        const response = await fetch('/api/ranking');
        const ranking = await response.json();
        
        document.getElementById('ranking-stats').innerHTML = `
            <div class="stat-card">
                <div class="stat-value">${ranking.ac_count}</div>
                <div class="stat-label">通过次数</div>
            </div>
            <div class="stat-card">
                <div class="stat-value">${ranking.submit_count}</div>
                <div class="stat-label">总提交次数</div>
            </div>
            <div class="stat-card">
                <div class="stat-value">${ranking.submit_count > 0 ? Math.round(ranking.ac_count / ranking.submit_count * 100) : 0}%</div>
                <div class="stat-label">通过率</div>
            </div>
        `;
    } catch (error) {
        console.error('加载统计信息失败:', error);
    }
}

function highlightCode(code) {
    const keywords = ['def', 'class', 'if', 'else', 'elif', 'for', 'while', 'return', 
                      'import', 'from', 'as', 'try', 'except', 'finally', 'with', 
                      'pass', 'break', 'continue', 'lambda', 'yield', 'raise', 
                      'assert', 'del', 'global', 'nonlocal', 'in', 'is', 'not',
                      'and', 'or', 'True', 'False', 'None', 'print', 'input',
                      'int', 'str', 'float', 'list', 'dict', 'tuple', 'set',
                      'range', 'len', 'sum', 'max', 'min', 'sorted', 'reversed',
                      'enumerate', 'zip', 'map', 'filter', 'any', 'all', 'abs',
                      'round', 'chr', 'ord', 'divmod', 'pow', 'complex', 'hex',
                      'oct', 'bin', 'bool'];
    
    let html = escapeHtml(code);
    
    html = html.replace(/(#.*?$)/gm, '<span class="comment">$1</span>');
    
    html = html.replace(/(['"])(?:(?!\1|\\).|\\.)*\1/g, function(match) {
        return '<span class="string">' + match + '</span>';
    });
    
    keywords.forEach(keyword => {
        const regex = new RegExp('\\b' + keyword + '\\b', 'g');
        html = html.replace(regex, '<span class="keyword">' + keyword + '</span>');
    });
    
    return html;
}

function showCode(code) {
    document.getElementById('modal-code').innerHTML = highlightCode(code);
    document.getElementById('code-modal').classList.add('show');
}

function closeModal() {
    document.getElementById('code-modal').classList.remove('show');
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatDate(dateStr) {
    const date = new Date(dateStr);
    return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
}

document.getElementById('code-modal').addEventListener('click', (e) => {
    if (e.target.id === 'code-modal') {
        closeModal();
    }
});
