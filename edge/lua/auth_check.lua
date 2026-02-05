-- Edge Layer: CIDR whitelist and header validation
-- Metrics: rejected requests (for Grafana)

local client_ip = ngx.var.remote_addr or ""
-- Allow private ranges and localhost for dev; override via env in K8s
local allowed_cidr = os.getenv("ALLOWED_CIDR") or "192.168.0.0/16,10.0.0.0/8,127.0.0.0/8,172.16.0.0/12"

local function ip_to_number(ip)
    if not ip or ip == "" then return nil end
    local n = 0
    for part in string.gmatch(ip, "%d+") do
        n = n * 256 + tonumber(part)
    end
    return n
end

-- Safe bit ops (LuaJIT/OpenResty has bit; some envs use bit32)
local band, lshift
do
    local ok, b = pcall(function() return bit or require("bit") end)
    if ok and b then
        band = b.band
        lshift = b.lshift
    end
end

local function parse_cidr(cidr)
    if not band or not lshift then return nil, nil end
    local base, bits = cidr:match("^([%d%.]+)/(%d+)$")
    if not base or not bits then return nil, nil end
    bits = tonumber(bits)
    if bits < 0 or bits > 32 then return nil, nil end
    local ipn = 0
    for part in string.gmatch(base, "%d+") do
        ipn = ipn * 256 + tonumber(part)
    end
    local mask = (bits == 32) and 0xFFFFFFFF or band(lshift(0xFFFFFFFF, 32 - bits), 0xFFFFFFFF)
    return band(ipn, mask), mask
end

local function ip_in_cidr(ip, cidr_list)
    -- Allow all if 0.0.0.0/0 or ::/0 is in the list (common in dev/docker)
    if cidr_list:match("0%.0%.0%.0/0") or cidr_list:match("::/0") then
        if not ip:match(":") then return true end
        if ip:match(":") and cidr_list:match("::/0") then return true end
    end
    if not band then
        -- No bit lib: allow localhost/private prefixes by string match
        if ip:match("^127%.") or ip:match("^10%.") or ip:match("^172%.1[6-9]%.") or ip:match("^172%.2%d%.") or ip:match("^172%.3[01]%.") or ip:match("^192%.168%.") then
            return true
        end
        return false
    end
    local ipn = ip_to_number(ip)
    if not ipn then return false end
    for cidr in string.gmatch(cidr_list, "[^,]+") do
        cidr = cidr:match("^%s*(.-)%s*$")
        local net, mask = parse_cidr(cidr)
        if net and band(ipn, mask) == net then
            return true
        end
    end
    return false
end

if not ip_in_cidr(client_ip, allowed_cidr) then
    local shdict = ngx.shared.cidr_cache
    if shdict then
        shdict:incr("rejected_cidr", 1)
        if shdict:get("rejected_cidr") == 1 then
            shdict:expire("rejected_cidr", 3600)
        end
    end
    ngx.status = ngx.HTTP_FORBIDDEN
    ngx.say("Access Denied: CIDR Block Not Whitelisted")
    ngx.exit(ngx.HTTP_FORBIDDEN)
end

-- Optional: require User-ID for manifest requests
if ngx.var.request_uri and not ngx.var.http_user_id and ngx.var.request_uri:find("/stream/") then
    ngx.status = ngx.HTTP_BAD_REQUEST
    ngx.say("Missing User-ID header")
    ngx.exit(ngx.HTTP_BAD_REQUEST)
end
