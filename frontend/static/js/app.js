(function () {
    var API_BASE = window.location.origin;
    var WS_URL = (window.location.protocol === 'https:' ? 'wss://' : 'ws://') + window.location.host + '/ws';

    var state = {
        boreholes: [],
        pipelines: [],
        pumpStations: [],
        alerts: [],
        kpi: { total_flow: 0, avg_concentration: 0, pump_efficiency: 0 },
        optimization: null,
        predictions: [],
        rulPredictions: [],
        powerSummary: null,
        selectedBorehole: null,
        camera: { x: 0, y: 0, zoom: 1 },
        isDragging: false,
        dragStart: { x: 0, y: 0 },
        camStart: { x: 0, y: 0 },
        ws: null,
        onBoreholeClick: function (bh) { BoreholeDetail.selectBorehole(bh); },
        onBackgroundClick: function () { BoreholeDetail.closeSidebar(); }
    };

    function init() {
        PipeNetwork.init(state);
        BoreholeDetail.init(state);
        BoreholeTunerPanel.init(state);
        PumpPredictorPanel.init(state);
        GasPowerLinkerPanel.init(state);
        EmergencySimulatorPanel.init(state);
        PowerDashboard.init(state);
        EmergencyPanel.init(state);
        setupUI();
        connectWebSocket();
        fetchAllData();
    }

    function setupUI() {
        document.getElementById('btn-optimize').addEventListener('click', function () {
            fetch(API_BASE + '/api/optimization/run', { method: 'POST' })
                .then(function (r) { return r.json(); })
                .then(function (data) {
                    if (data.status === 'running') {
                        BoreholeDetail.showOptimizationPanel({ total_concentration: 0, recommendations: null, message: data.message });
                    } else {
                        BoreholeDetail.showOptimizationPanel(data);
                    }
                })
                .catch(function () { alert('优化计算请求失败'); });
        });
        document.getElementById('btn-alerts').addEventListener('click', function () {
            var list = document.getElementById('alert-list');
            list.style.display = list.style.display === 'none' ? 'block' : 'none';
        });
        document.getElementById('alert-toggle').addEventListener('click', function () {
            var list = document.getElementById('alert-list');
            list.style.display = list.style.display === 'none' ? 'block' : 'none';
        });
        document.getElementById('opt-close').addEventListener('click', function () {
            document.getElementById('optimization-panel').classList.add('hidden');
        });
        document.getElementById('opt-apply-btn').addEventListener('click', function () {
            alert('调控指令已下发至PLC，等待执行反馈...');
        });
        document.getElementById('btn-prediction').addEventListener('click', function () {
            togglePanel('prediction-panel');
            BoreholeTunerPanel.fetchPredictions();
        });
        document.getElementById('pred-close').addEventListener('click', function () {
            document.getElementById('prediction-panel').classList.add('hidden');
        });
        document.getElementById('btn-maintenance').addEventListener('click', function () {
            togglePanel('maintenance-panel');
            PumpPredictorPanel.fetchRULPredictions();
        });
        document.getElementById('maint-close').addEventListener('click', function () {
            document.getElementById('maintenance-panel').classList.add('hidden');
        });
        document.getElementById('btn-power').addEventListener('click', function () {
            togglePanel('power-panel');
            PowerDashboard.fetchAndRender();
        });
        document.getElementById('power-close').addEventListener('click', function () {
            document.getElementById('power-panel').classList.add('hidden');
        });
        document.getElementById('btn-emergency').addEventListener('click', function () {
            togglePanel('emergency-panel');
            EmergencyPanel.show();
        });
        document.getElementById('emerg-close').addEventListener('click', function () {
            EmergencyPanel.hide();
        });
        document.getElementById('em-create-btn').addEventListener('click', function () {
            var sType = document.getElementById('em-scenario-type').value;
            var eType = document.getElementById('em-epicenter-type').value;
            var eId = parseInt(document.getElementById('em-epicenter-id').value);
            var sev = document.getElementById('em-severity').value;
            var nameMap = { pipeline_leak: '管网泄漏', pump_failure: '泵站故障', gas_over_concentration: '瓦斯超限' };
            EmergencyPanel.createScenario(
                nameMap[sType] + '-' + eType + eId,
                sType,
                nameMap[sType] + '应急场景',
                eType, eId, sev
            ).then(function () {
                EmergencyPanel.fetchScenarios();
            }).catch(function () { alert('创建失败'); });
        });
    }

    function togglePanel(panelId) {
        var panels = ['prediction-panel', 'maintenance-panel', 'power-panel', 'emergency-panel', 'optimization-panel'];
        for (var i = 0; i < panels.length; i++) {
            if (panels[i] !== panelId) {
                document.getElementById(panels[i]).classList.add('hidden');
            }
        }
        var el = document.getElementById(panelId);
        el.classList.toggle('hidden');
    }

    function fetchAllData() {
        fetch(API_BASE + '/api/boreholes')
            .then(function (r) { return r.json(); })
            .then(function (d) { state.boreholes = d || []; PipeNetwork.render(); })
            .catch(function () { });
        fetch(API_BASE + '/api/pipelines')
            .then(function (r) { return r.json(); })
            .then(function (d) { state.pipelines = d || []; PipeNetwork.render(); })
            .catch(function () { });
        fetch(API_BASE + '/api/pump-stations')
            .then(function (r) { return r.json(); })
            .then(function (d) { state.pumpStations = d || []; PipeNetwork.render(); })
            .catch(function () { });
        fetchKPI();
        fetchAlerts();
        fetch(API_BASE + '/api/optimization/latest')
            .then(function (r) { return r.json(); })
            .then(function (d) { if (d && d.id) { state.optimization = d; PipeNetwork.render(); } })
            .catch(function () { });
    }

    function fetchKPI() {
        fetch(API_BASE + '/api/kpi')
            .then(function (r) { return r.json(); })
            .then(function (d) {
                state.kpi = d || {};
                document.getElementById('kpi-total-flow').textContent = (d.total_flow || 0).toFixed(1);
                document.getElementById('kpi-avg-conc').textContent = (d.avg_concentration || 0).toFixed(1);
                document.getElementById('kpi-pump-eff').textContent = (d.pump_efficiency || 0).toFixed(1);
            })
            .catch(function () { });
    }

    function fetchAlerts() {
        fetch(API_BASE + '/api/alerts')
            .then(function (r) { return r.json(); })
            .then(function (d) {
                state.alerts = d || [];
                renderAlerts();
            })
            .catch(function () { });
    }

    function fetchPredictions() {
        fetch(API_BASE + '/api/borehole-predictions')
            .then(function (r) { return r.json(); })
            .then(function (d) {
                state.predictions = d || [];
                renderPredictions();
            })
            .catch(function () { });
    }

    function renderPredictions() {
        var el = document.getElementById('pred-content');
        if (!el) return;
        var html = '';
        var preds = state.predictions;
        if (preds.length === 0) {
            html = '<div style="text-align:center;color:#667788;padding:20px;">暂无预测数据，系统每5分钟自动分析</div>';
        } else {
            html += '<div class="pred-summary">共 ' + preds.length + ' 个钻孔预测，';
            var atRisk = preds.filter(function (p) { return p.predicted_days_to_low < 7; }).length;
            html += '<span class="pred-risk">' + atRisk + ' 个即将进入低效期</span></div>';
            for (var i = 0; i < preds.length; i++) {
                var p = preds[i];
                var riskClass = p.predicted_days_to_low < 3 ? 'pred-critical' : (p.predicted_days_to_low < 7 ? 'pred-warning' : 'pred-normal');
                html += '<div class="pred-item ' + riskClass + '">' +
                    '<div class="pred-name">' + p.borehole_name + '</div>' +
                    '<div class="pred-details">' +
                    '<span>衰减率: ' + p.decay_rate.toFixed(4) + '/h</span>' +
                    '<span>预计低效: ' + p.predicted_days_to_low.toFixed(1) + '天</span>' +
                    '<span>当前浓度: ' + p.current_concentration.toFixed(1) + '%</span>' +
                    '<span>7天后: ' + p.predicted_concentration_7d.toFixed(1) + '%</span></div>';
                if (p.pressure_reallocated > 0) {
                    html += '<div class="pred-rec">' + p.recommendation + '</div>';
                }
                html += '</div>';
            }
        }
        el.innerHTML = html;
    }

    function fetchRULPredictions() {
        fetch(API_BASE + '/api/pump-rul-predictions')
            .then(function (r) { return r.json(); })
            .then(function (d) {
                state.rulPredictions = d || [];
                renderRULPredictions();
            })
            .catch(function () { });
    }

    function renderRULPredictions() {
        var el = document.getElementById('maint-content');
        if (!el) return;
        var html = '';
        var preds = state.rulPredictions;
        if (preds.length === 0) {
            html = '<div style="text-align:center;color:#667788;padding:20px;">暂无维护预测数据，系统每5分钟自动分析</div>';
        } else {
            var byStation = {};
            for (var i = 0; i < preds.length; i++) {
                var p = preds[i];
                if (!byStation[p.pump_station_name]) byStation[p.pump_station_name] = [];
                byStation[p.pump_station_name].push(p);
            }
            var keys = Object.keys(byStation);
            for (var ki = 0; ki < keys.length; ki++) {
                var comps = byStation[keys[ki]];
                html += '<div class="maint-station"><h4>' + keys[ki] + '</h4>';
                for (var ci = 0; ci < comps.length; ci++) {
                    var c = comps[ci];
                    var healthPct = (c.health_score * 100).toFixed(0);
                    var barColor = c.risk_level === 'high' ? '#f44336' : (c.risk_level === 'medium' ? '#ffc107' : '#00e676');
                    html += '<div class="maint-component">' +
                        '<div class="maint-comp-header">' +
                        '<span class="maint-comp-name">' + c.component_name + '</span>' +
                        '<span class="maint-urgency">紧急度: ' + c.maintenance_urgency + '/10</span></div>' +
                        '<div class="maint-health-bar"><div class="maint-health-fill" style="width:' + healthPct + '%;background:' + barColor + '"></div></div>' +
                        '<div class="maint-stats">' +
                        '<span>健康度: ' + healthPct + '%</span>' +
                        '<span>剩余寿命: ' + c.remaining_useful_life_hours.toFixed(0) + 'h</span>' +
                        '<span class="maint-risk ' + c.risk_level + '">' + c.risk_level + '</span></div>' +
                        '<div class="maint-rec">' + c.recommendation + '</div></div>';
                }
                html += '</div>';
            }
        }
        el.innerHTML = html;
    }

    function renderAlerts() {
        var list = document.getElementById('alert-list');
        var count = document.getElementById('alert-count');
        count.textContent = state.alerts.length;
        var html = '';
        for (var i = 0; i < state.alerts.length; i++) {
            var a = state.alerts[i];
            html += '<div class="alert-item ' + a.level + '">' +
                '<div>' + a.message + '</div>' +
                '<div class="alert-time">' + (a.created_at || '') + '</div></div>';
        }
        list.innerHTML = html;
    }

    function connectWebSocket() {
        state.ws = new WebSocket(WS_URL);
        state.ws.onopen = function () { console.log('WS connected'); };
        state.ws.onmessage = function (evt) {
            try {
                var msg = JSON.parse(evt.data);
                handleWSMessage(msg);
            } catch (e) { }
        };
        state.ws.onclose = function () {
            setTimeout(connectWebSocket, 3000);
        };
        state.ws.onerror = function () { state.ws.close(); };
    }

    function handleWSMessage(msg) {
        if (msg.type === 'borehole_update') {
            for (var i = 0; i < state.boreholes.length; i++) {
                if (state.boreholes[i].id === msg.data.borehole_id) {
                    state.boreholes[i].gas_flow = msg.data.gas_flow;
                    state.boreholes[i].gas_concentration = msg.data.gas_concentration;
                    state.boreholes[i].negative_pressure = msg.data.negative_pressure;
                    state.boreholes[i].temperature = msg.data.temperature;
                    state.boreholes[i].score = computeScore(msg.data.gas_concentration, msg.data.gas_flow);
                    break;
                }
            }
            PipeNetwork.render();
            fetchKPI();
        } else if (msg.type === 'alert') {
            state.alerts.unshift(msg.data);
            renderAlerts();
        } else if (msg.type === 'optimization') {
            state.optimization = msg.data;
            BoreholeDetail.showOptimizationPanel(msg.data);
        } else if (msg.type === 'kpi_update') {
            state.kpi = msg.data;
            document.getElementById('kpi-total-flow').textContent = (msg.data.total_flow || 0).toFixed(1);
            document.getElementById('kpi-avg-conc').textContent = (msg.data.avg_concentration || 0).toFixed(1);
            document.getElementById('kpi-pump-eff').textContent = (msg.data.pump_efficiency || 0).toFixed(1);
        } else if (msg.type === 'borehole_prediction') {
            BoreholeTunerPanel.onWSMessage(msg.data);
        } else if (msg.type === 'pump_rul_prediction') {
            PumpPredictorPanel.onWSMessage(msg.data);
        } else if (msg.type === 'power_update') {
            GasPowerLinkerPanel.onWSMessage(msg.data);
        } else if (msg.type === 'emergency_step_executed') {
            EmergencySimulatorPanel.onWSMessage(msg.type, msg.data);
        } else if (msg.type === 'emergency_drill_completed') {
            EmergencySimulatorPanel.onWSMessage(msg.type, msg.data);
        }
    }

    function computeScore(conc, flow) {
        var s = (conc / 70.0) * 0.6 + (flow / 5.0) * 0.4;
        if (s < 0) s = 0;
        if (s > 1) s = 1;
        return s;
    }

    document.addEventListener('DOMContentLoaded', init);
})();
