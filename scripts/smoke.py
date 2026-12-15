"""Local Compose only. Places one bet for a demo player."""
import base64, hashlib, html, http.cookiejar, json, re, secrets, ssl, time
from urllib import request, parse, error

root = "https://localhost:8443/"
oidc = root + "realms/Casino/protocol/openid-connect/"
client = request.build_opener(request.HTTPSHandler(context=ssl.create_default_context(cafile="build/cert.pem")),
                              request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
verifier = secrets.token_urlsafe(48)
challenge = base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).decode().rstrip("=")
common = dict(client_id="casino-web", redirect_uri=root)
url = oidc + "auth?" + parse.urlencode(dict(**common, response_type="code", scope="openid", code_challenge_method="S256", code_challenge=challenge))
page = client.open(url, timeout=10).read().decode()
action = html.unescape(re.search(r'<form[^>]*action="([^"]+)"', page).group(1))
redirect = client.open(action, b"username=tester&password=player", timeout=10).url
code = parse.parse_qs(parse.urlsplit(redirect).query)["code"][0]
data = parse.urlencode(dict(**common, grant_type="authorization_code", code=code, code_verifier=verifier)).encode()
token = json.load(client.open(oidc+"token", data, timeout=10))["access_token"]

def api(path, body=None, auth=True):
    headers = {"Content-Type": "application/json"}
    if auth:
        headers["Authorization"] = "Bearer " + token
    req = request.Request(root+"api/v1/"+path, json.dumps(body).encode() if body else None, headers)
    return json.load(client.open(req, timeout=10))

for path, body, auth, status in [("players/me/balance",None,False,401),("rounds",dict(gameId="coin",choice="heads",bet=101),True,400)]:
    try:
        api(path,body,auth)
        raise AssertionError("request should fail")
    except error.HTTPError as e:
        assert e.code == status, e.code
assert api("games/coin/rules")["maxBet"] == 100
balance = api("players/me/balance")["balance"]
r = api("rounds",dict(gameId="coin",choice="heads",bet=1))
for _ in range(60):
    time.sleep(.5)
    r = api("rounds/"+r["roundId"])
    if r["status"] == "FINISHED":
        break
assert r["status"] == "FINISHED", r
assert api("players/me/balance")["balance"] == balance - 1 + r["payout"]
assert api("players/me/rounds")[0]["roundId"] == r["roundId"]
print("OK", r)
