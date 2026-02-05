-- Prometheus-style metrics for Grafana (rejected CIDR, etc.)
local shdict = ngx.shared.cidr_cache
local rejected = 0
if shdict then
    rejected = shdict:get("rejected_cidr") or 0
end
ngx.say("# HELP edge_rejected_cidr_total Total requests rejected by CIDR check")
ngx.say("# TYPE edge_rejected_cidr_total counter")
ngx.say("edge_rejected_cidr_total " .. tostring(rejected))
