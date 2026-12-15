const $ = s => document.querySelector(s)
const oidc = '/realms/Casino/protocol/openid-connect/'
const client_id = 'casino-web', redirect_uri = location.origin + '/'
const encode = bytes => btoa(String.fromCharCode(...new Uint8Array(bytes))).replaceAll('+','-').replaceAll('/','_').replaceAll('=','')
const random = () => encode(crypto.getRandomValues(new Uint8Array(32)))
const message = text => $('#message').textContent = text
let token, refresh
async function authorize(endpoint) {
  const state = random(), verifier = random()
  sessionStorage.state = state
  sessionStorage.verifier = verifier
  const code_challenge = encode(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(verifier)))
  location.assign(oidc+endpoint+'?'+new URLSearchParams({client_id,redirect_uri,response_type:'code',scope:'openid',state,code_challenge,code_challenge_method:'S256'}))
}
async function exchange(params){
  const res = await fetch(oidc+'token',{method:'POST',body:new URLSearchParams({client_id,...params})})
  if(!res.ok) throw Error('Войдите снова')
  const data = await res.json()
  token = data.access_token
  refresh = data.refresh_token
}
async function api(path,body,retry=true){
  const res = await fetch('/api/v1/'+path,{method:body?'POST':'GET',headers:{Authorization:'Bearer '+token,'Content-Type':'application/json'},body:JSON.stringify(body)})
  if(res.status===401 && retry){
    await exchange({grant_type:'refresh_token',refresh_token:refresh})
    return api(path,body,false)
  }
  if(!res.ok) throw Error('Не удалось получить ответ. Обновите страницу для проверки истории.')
  return res.json()
}
const side = value => value==='heads'?'Орёл':'Решка'
function result(r){
  if(r.status==='REFUNDED') return 'Возврат'
  if(r.status==='REJECTED') return r.reason==='insufficient funds'?'Недостаточно фишек':'Отказ'
  if(r.status!=='FINISHED') return 'Расчёт…'
  return side(r.outcome)+' · '+(r.payout?'+'+r.bet:'−'+r.bet)
}
async function update(){
  $('#balance').textContent = (await api('players/me/balance')).balance
  const rounds = await api('players/me/rounds')
  if(rounds.length) $('#history').replaceChildren(...rounds.map(r=>{
    const row = document.createElement('div'), label=document.createElement('span')
    label.textContent = side(r.choice)+' × '+r.bet
    row.append(label,result(r))
    return row
  }))
}
$('form').onsubmit = async ev=>{
  ev.preventDefault()
  const form = ev.target
  $('fieldset').disabled = true
  try{
    message('Идёт расчёт…')
    let r = await api('rounds',{gameId:'coin',choice:form.side.value,bet:Number(form.bet.value)})
    for(let i=0;i<60 && ['DEBIT','CREDIT','REFUND'].includes(r.status);i++){
      await new Promise(resolve=>setTimeout(resolve,500))
      r = await api('rounds/'+r.roundId)
    }
    $('#coin').textContent = r.outcome ? (r.outcome==='heads'?'★':'1') : '·'
    message(result(r))
    await update()
  }catch(e){message(e.message)}finally{$('fieldset').disabled=false}
}
$('#login').onclick = () => authorize('auth')
$('#register').onclick = () => authorize('registrations')
const query = new URLSearchParams(location.search)
if(query.has('code')){
  history.replaceState(null,'','/')
  try{
    if(!sessionStorage.state || query.get('state')!==sessionStorage.state) throw Error('Повторите вход')
    const code_verifier = sessionStorage.verifier
    sessionStorage.clear()
    await exchange({grant_type:'authorization_code',code:query.get('code'),redirect_uri,code_verifier})
    $('#register').hidden = true
    $('#login').textContent = 'Выйти'
    $('#login').onclick = ()=>location.assign(oidc+'logout?'+new URLSearchParams({client_id,post_logout_redirect_uri:redirect_uri}))
    await update()
    message('Выберите сторону монеты')
    $('fieldset').disabled=false
  }catch(e){message(e.message)}
}
