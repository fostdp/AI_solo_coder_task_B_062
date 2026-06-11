var EmergencyPanel = (function () {
    var API_BASE = window.location.origin;
    var state = null;

    function init(st) {
        state = st;
    }

    function show() {
        document.getElementById('emergency-panel').classList.remove('hidden');
        fetchScenarios();
        fetchDrillRecords();
    }

    function hide() {
        document.getElementById('emergency-panel').classList.add('hidden');
    }

    function fetchScenarios() {
        fetch(API_BASE + '/api/emergency/scenarios')
            .then(function (r) { return r.json(); })
            .then(function (d) { renderScenarios(d || []); })
            .catch(function () {});
    }

    function renderScenarios(scenarios) {
        var el = document.getElementById('emergency-scenario-list');
        if (!el) return;
        var html = '';
        for (var i = 0; i < scenarios.length; i++) {
            var s = scenarios[i];
            var statusClass = s.status === 'active' ? 'em-status-active' : (s.status === 'completed' ? 'em-status-done' : 'em-status-draft');
            html += '<div class="em-scenario-item">' +
                '<div class="em-scenario-header">' +
                '<span class="em-scenario-name">' + s.name + '</span>' +
                '<span class="em-status-badge ' + statusClass + '">' + s.status + '</span></div>' +
                '<div class="em-scenario-info">' + s.scenario_type + ' | ' + s.severity + '</div>' +
                '<div class="em-scenario-actions">';
            if (s.status === 'draft' || s.status === 'ready') {
                html += '<button class="btn-sm btn-drill" data-id="' + s.id + '">启动演练</button>';
            }
            html += '<button class="btn-sm btn-steps" data-id="' + s.id + '">查看步骤</button></div></div>';
        }
        el.innerHTML = html;
        bindScenarioButtons();
    }

    function bindScenarioButtons() {
        var drillBtns = document.querySelectorAll('.btn-drill');
        for (var i = 0; i < drillBtns.length; i++) {
            drillBtns[i].addEventListener('click', function () {
                var id = this.getAttribute('data-id');
                if (confirm('确认启动应急演练？')) {
                    startDrill(parseInt(id));
                }
            });
        }
        var stepBtns = document.querySelectorAll('.btn-steps');
        for (var i = 0; i < stepBtns.length; i++) {
            stepBtns[i].addEventListener('click', function () {
                var id = this.getAttribute('data-id');
                fetchSteps(parseInt(id));
            });
        }
    }

    function fetchSteps(scenarioId) {
        fetch(API_BASE + '/api/emergency/scenarios/' + scenarioId + '/steps')
            .then(function (r) { return r.json(); })
            .then(function (d) { renderSteps(d || []); })
            .catch(function () {});
    }

    function renderSteps(steps) {
        var el = document.getElementById('emergency-steps-list');
        if (!el) return;
        var html = '';
        for (var i = 0; i < steps.length; i++) {
            var s = steps[i];
            var statusColor = s.status === 'executed' ? '#00e676' : (s.status === 'pending' ? '#ffc107' : '#f44336');
            html += '<div class="em-step-item">' +
                '<div class="em-step-order" style="border-color:' + statusColor + '">' + s.step_order + '</div>' +
                '<div class="em-step-detail">' +
                '<div class="em-step-desc">' + (s.description || s.action + ' ' + s.target_type + '#' + s.target_id) + '</div>' +
                '<div class="em-step-meta">延迟 ' + s.delay_seconds + 's | ' + s.action + ' → ' + s.action_value + '</div></div>' +
                '<div class="em-step-status" style="color:' + statusColor + '">' + s.status + '</div></div>';
        }
        el.innerHTML = html;
    }

    function startDrill(scenarioId) {
        fetch(API_BASE + '/api/emergency/scenarios/' + scenarioId + '/drill', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ drill_name: '应急演练-' + scenarioId })
        })
        .then(function (r) { return r.json(); })
        .then(function (d) {
            alert('演练已启动，正在执行停机序列...');
            pollActiveDrill();
        })
        .catch(function () { alert('演练启动失败'); });
    }

    function pollActiveDrill() {
        var interval = setInterval(function () {
            fetch(API_BASE + '/api/emergency/active-drill')
                .then(function (r) { return r.json(); })
                .then(function (d) {
                    if (!d || !d.id) {
                        clearInterval(interval);
                        fetchDrillRecords();
                        fetchScenarios();
                        return;
                    }
                    renderActiveDrill(d);
                })
                .catch(function () { clearInterval(interval); });
        }, 2000);
    }

    function renderActiveDrill(drill) {
        var el = document.getElementById('emergency-active-drill');
        if (!el) return;
        el.innerHTML = '<div class="em-active-drill">' +
            '<div class="em-active-name">' + drill.drill_name + '</div>' +
            '<div class="em-active-progress">步骤: ' + drill.steps_completed + ' / ' + drill.steps_total + '</div>' +
            '<div class="em-active-bar"><div class="em-active-bar-fill" style="width:' + (drill.steps_total > 0 ? drill.steps_completed / drill.steps_total * 100 : 0) + '%"></div></div></div>';
    }

    function fetchDrillRecords() {
        fetch(API_BASE + '/api/emergency/drills')
            .then(function (r) { return r.json(); })
            .then(function (d) { renderDrillRecords(d || []); })
            .catch(function () {});
    }

    function renderDrillRecords(records) {
        var el = document.getElementById('emergency-drill-records');
        if (!el) return;
        var html = '';
        for (var i = 0; i < records.length; i++) {
            var r = records[i];
            var scoreColor = r.score >= 80 ? '#00e676' : (r.score >= 50 ? '#ffc107' : '#f44336');
            html += '<div class="em-drill-item">' +
                '<div class="em-drill-name">' + r.drill_name + '</div>' +
                '<div class="em-drill-stats">' +
                '<span style="color:' + scoreColor + '">评分: ' + r.score.toFixed(1) + '</span>' +
                '<span>响应: ' + (r.total_response_time_ms / 1000).toFixed(1) + 's</span>' +
                '<span>步骤: ' + r.steps_completed + '/' + r.steps_total + '</span></div></div>';
        }
        el.innerHTML = html;
    }

    function createScenario(name, type, description, epicenterType, epicenterId, severity) {
        return fetch(API_BASE + '/api/emergency/scenarios', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                name: name,
                scenario_type: type,
                description: description,
                epicenter_type: epicenterType,
                epicenter_id: epicenterId,
                severity: severity
            })
        }).then(function (r) { return r.json(); });
    }

    return {
        init: init,
        show: show,
        hide: hide,
        fetchScenarios: fetchScenarios,
        createScenario: createScenario
    };
})();
