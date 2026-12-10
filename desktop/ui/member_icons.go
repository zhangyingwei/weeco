package appui

import (
	"strings"
	"sync"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Agent marks identify the product a row configures; they are not a claim
// that the product endorses weeco. The sources are public marks:
//   - Claude: the Claude spark from LobeHub icons (MIT).
//   - Codex: the Codex mark from LobeHub icons (MIT).
//   - Pi: the pixel logo from pi.dev/logo.svg.
//   - OMP: the repository mark from github.com/can1357/oh-my-pi (MIT).
//
// Each badge keeps the product's own colors on a 16-point rounded tile. The
// row shows it at 20 points, menus at 16.
var (
	claudeBadge = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="#F4F1EA"/><rect x="0.5" y="0.5" width="15" height="15" rx="3.5" fill="none" stroke="#DCD6C9"/><g transform="translate(2 2) scale(0.5)"><path d="M4.709 15.955l4.72-2.647.08-.23-.08-.128H9.2l-.79-.048-2.698-.073-2.339-.097-2.266-.122-.571-.121L0 11.784l.055-.352.48-.321.686.06 1.52.103 2.278.158 1.652.097 2.449.255h.389l.055-.157-.134-.098-.103-.097-2.358-1.596-2.552-1.688-1.336-.972-.724-.491-.364-.462-.158-1.008.656-.722.881.06.225.061.893.686 1.908 1.476 2.491 1.833.365.304.145-.103.019-.073-.164-.274-1.355-2.446-1.446-2.49-.644-1.032-.17-.619a2.97 2.97 0 01-.104-.729L6.283.134 6.696 0l.996.134.42.364.62 1.414 1.002 2.229 1.555 3.03.456.898.243.832.091.255h.158V9.01l.128-1.706.237-2.095.23-2.695.08-.76.376-.91.747-.492.584.28.48.685-.067.444-.286 1.851-.559 2.903-.364 1.942h.212l.243-.242.985-1.306 1.652-2.064.73-.82.85-.904.547-.431h1.033l.76 1.129-.34 1.166-1.064 1.347-.881 1.142-1.264 1.7-.79 1.36.073.11.188-.02 2.856-.606 1.543-.28 1.841-.315.833.388.091.395-.328.807-1.969.486-2.309.462-3.439.813-.042.03.049.061 1.549.146.662.036h1.622l3.02.225.79.522.474.638-.079.485-1.215.62-1.64-.389-3.829-.91-1.312-.329h-.182v.11l1.093 1.068 2.006 1.81 2.509 2.33.127.578-.322.455-.34-.049-2.205-1.657-.851-.747-1.926-1.62h-.128v.17l.444.649 2.345 3.521.122 1.08-.17.353-.608.213-.668-.122-1.374-1.925-1.415-2.167-1.143-1.943-.14.08-.674 7.254-.316.37-.729.28-.607-.461-.322-.747.322-1.476.389-1.924.315-1.53.286-1.9.17-.632-.012-.042-.14.018-1.434 1.967-2.18 2.945-1.726 1.845-.414.164-.717-.37.067-.662.401-.589 2.388-3.036 1.44-1.882.93-1.086-.006-.158h-.055L4.132 18.56l-1.13.146-.487-.456.061-.746.231-.243 1.908-1.312-.006.006z" fill="#D97757"/></g></svg>`))
	codexBadge  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><g transform="scale(0.6666667)"><path d="M19.503 0H4.496A4.496 4.496 0 000 4.496v15.007A4.496 4.496 0 004.496 24h15.007A4.496 4.496 0 0024 19.503V4.496A4.496 4.496 0 0019.503 0z" fill="#FFFFFF"/><path d="M9.064 3.344a4.578 4.578 0 012.285-.312c1 .115 1.891.54 2.673 1.275.01.01.024.017.037.021a.09.09 0 00.043 0 4.55 4.55 0 013.046.275l.047.022.116.057a4.581 4.581 0 012.188 2.399c.209.51.313 1.041.315 1.595a4.24 4.24 0 01-.134 1.223.123.123 0 00.03.115c.594.607.988 1.33 1.183 2.17.289 1.425-.007 2.71-.887 3.854l-.136.166a4.548 4.548 0 01-2.201 1.388.123.123 0 00-.081.076c-.191.551-.383 1.023-.74 1.494-.9 1.187-2.222 1.846-3.711 1.838-1.187-.006-2.239-.44-3.157-1.302a.107.107 0 00-.105-.024c-.388.125-.78.143-1.204.138a4.441 4.441 0 01-1.945-.466 4.544 4.544 0 01-1.61-1.335c-.152-.202-.303-.392-.414-.617a5.81 5.81 0 01-.37-.961 4.582 4.582 0 01-.014-2.298.124.124 0 00.006-.056.085.085 0 00-.027-.048 4.467 4.467 0 01-1.034-1.651 3.896 3.896 0 01-.251-1.192 5.189 5.189 0 01.141-1.6c.337-1.112.982-1.985 1.933-2.618.212-.141.413-.251.601-.33.215-.089.43-.164.646-.227a.098.098 0 00.065-.066 4.51 4.51 0 01.829-1.615 4.535 4.535 0 011.837-1.388zm3.482 10.565a.637.637 0 000 1.272h3.636a.637.637 0 100-1.272h-3.636zM8.462 9.23a.637.637 0 00-1.106.631l1.272 2.224-1.266 2.136a.636.636 0 101.095.649l1.454-2.455a.636.636 0 00.005-.64L8.462 9.23z" fill="url(#codex-gradient)"/><defs><linearGradient gradientUnits="userSpaceOnUse" id="codex-gradient" x1="12" x2="12" y1="3" y2="21"><stop stop-color="#B1A7FF"/><stop offset=".5" stop-color="#7A9DFF"/><stop offset="1" stop-color="#3941FF"/></linearGradient></defs></g><rect x="0.4" y="0.4" width="15.2" height="15.2" rx="3" fill="none" stroke="#E2E2E8" stroke-width="0.8"/></svg>`))
	piBadge     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="#FFFFFF"/><rect x="0.5" y="0.5" width="15" height="15" rx="3.5" fill="none" stroke="#E2E2E8"/><g transform="scale(0.02)"><path fill="#F09082" d="M165.29 165.29H517.36V400H400V282.65H165.29Z"/><path fill="#4D9ABF" d="M165.29 282.65H282.65V400H400V517.36H282.65V634.72H165.29Z"/><path fill="#F1BE58" d="M517.36 400H634.72V634.72H517.36Z"/></g></svg>`))
	ompBadge    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="#111111"/><rect x="0.5" y="0.5" width="15" height="15" rx="3.5" fill="none" stroke="#333333"/><g transform="translate(1.5 3.2) scale(0.1083333)"><rect x="10" y="8" width="100" height="12" rx="2" fill="#FAFAFA"/><rect x="25" y="20" width="12" height="62" rx="2" fill="#FAFAFA"/><rect x="75" y="20" width="12" height="45" rx="2" fill="#FAFAFA"/><rect x="71" y="55" width="20" height="16" rx="3" fill="#F97316"/><rect x="76" y="59" width="3" height="8" rx="1" fill="#0D0D0D"/><rect x="82" y="59" width="3" height="8" rx="1" fill="#0D0D0D"/><circle cx="18" cy="14" r="2" fill="#FAFAFA" opacity="0.8"/><circle cx="102" cy="14" r="2" fill="#FAFAFA" opacity="0.8"/></g></svg>`))
	// Model vendors. Gateways list models as provider-prefixed selectors
	// (deepseek/…, minimax-cn/…, zcode/GLM-…), so the vendor, not the Agent,
	// is what the menu should show. Marks come from LobeHub Icons (MIT).
	deepseekBadge = brandBadge(`<g transform="translate(2 2) scale(0.5)"><path d="M23.748 4.482c-.254-.124-.364.113-.512.234-.051.039-.094.09-.137.136-.372.397-.806.657-1.373.626-.829-.046-1.537.214-2.163.848-.133-.782-.575-1.248-1.247-1.548-.352-.156-.708-.311-.955-.65-.172-.241-.219-.51-.305-.774-.055-.16-.11-.323-.293-.35-.2-.031-.278.136-.356.276-.313.572-.434 1.202-.422 1.84.027 1.436.633 2.58 1.838 3.393.137.093.172.187.129.323-.082.28-.18.552-.266.833-.055.179-.137.217-.329.14a5.526 5.526 0 01-1.736-1.18c-.857-.828-1.631-1.742-2.597-2.458a11.365 11.365 0 00-.689-.471c-.985-.957.13-1.743.388-1.836.27-.098.093-.432-.779-.428-.872.004-1.67.295-2.687.684a3.055 3.055 0 01-.465.137 9.597 9.597 0 00-2.883-.102c-1.885.21-3.39 1.102-4.497 2.623C.082 8.606-.231 10.684.152 12.85c.403 2.284 1.569 4.175 3.36 5.653 1.858 1.533 3.997 2.284 6.438 2.14 1.482-.085 3.133-.284 4.994-1.86.47.234.962.327 1.78.397.63.059 1.236-.03 1.705-.128.735-.156.684-.837.419-.961-2.155-1.004-1.682-.595-2.113-.926 1.096-1.296 2.746-2.642 3.392-7.003.05-.347.007-.565 0-.845-.004-.17.035-.237.23-.256a4.173 4.173 0 001.545-.475c1.396-.763 1.96-2.015 2.093-3.517.02-.23-.004-.467-.247-.588zM11.581 18c-2.089-1.642-3.102-2.183-3.52-2.16-.392.024-.321.471-.235.763.09.288.207.486.371.739.114.167.192.416-.113.603-.673.416-1.842-.14-1.897-.167-1.361-.802-2.5-1.86-3.301-3.307-.774-1.393-1.224-2.887-1.298-4.482-.02-.386.093-.522.477-.592a4.696 4.696 0 011.529-.039c2.132.312 3.946 1.265 5.468 2.774.868.86 1.525 1.887 2.202 2.891.72 1.066 1.494 2.082 2.48 2.914.348.292.625.514.891.677-.802.09-2.14.11-3.054-.614zm1-6.44a.306.306 0 01.415-.287.302.302 0 01.2.288.306.306 0 01-.31.307.303.303 0 01-.304-.308zm3.11 1.596c-.2.081-.399.151-.59.16a1.245 1.245 0 01-.798-.254c-.274-.23-.47-.358-.552-.758a1.73 1.73 0 01.016-.588c.07-.327-.008-.537-.239-.727-.187-.156-.426-.199-.688-.199a.559.559 0 01-.254-.078c-.11-.054-.2-.19-.114-.358.028-.054.16-.186.192-.21.356-.202.767-.136 1.146.016.352.144.618.408 1.001.782.391.451.462.576.685.914.176.265.336.537.445.848.067.195-.019.354-.25.452z" fill="#4D6BFE"></path></g>`)
	geminiBadge   = brandBadge(`<defs><linearGradient gradientUnits="userSpaceOnUse" id="weeco-gemini-a" x1="7" x2="11" y1="15.5" y2="12"><stop stop-color="#08B962"></stop><stop offset="1" stop-color="#08B962" stop-opacity="0"></stop></linearGradient><linearGradient gradientUnits="userSpaceOnUse" id="weeco-gemini-b" x1="8" x2="11.5" y1="5.5" y2="11"><stop stop-color="#F94543"></stop><stop offset="1" stop-color="#F94543" stop-opacity="0"></stop></linearGradient><linearGradient gradientUnits="userSpaceOnUse" id="weeco-gemini-c" x1="3.5" x2="17.5" y1="13.5" y2="12"><stop stop-color="#FABC12"></stop><stop offset=".46" stop-color="#FABC12" stop-opacity="0"></stop></linearGradient></defs><g transform="translate(2 2) scale(0.5)"><path d="M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z" fill="#3186FF"></path><path d="M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z" fill="url(#weeco-gemini-a)"></path><path d="M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z" fill="url(#weeco-gemini-b)"></path><path d="M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z" fill="url(#weeco-gemini-c)"></path></g>`)
	minimaxBadge  = brandBadge(`<defs><linearGradient id="weeco-minimax-a" x1="0%" x2="100.182%" y1="50.057%" y2="50.057%"><stop offset="0%" stop-color="#E2167E"></stop><stop offset="100%" stop-color="#FE603C"></stop></linearGradient></defs><g transform="translate(2 2) scale(0.5)"><path d="M16.278 2c1.156 0 2.093.927 2.093 2.07v12.501a.74.74 0 00.744.709.74.74 0 00.743-.709V9.099a2.06 2.06 0 012.071-2.049A2.06 2.06 0 0124 9.1v6.561a.649.649 0 01-.652.645.649.649 0 01-.653-.645V9.1a.762.762 0 00-.766-.758.762.762 0 00-.766.758v7.472a2.037 2.037 0 01-2.048 2.026 2.037 2.037 0 01-2.048-2.026v-12.5a.785.785 0 00-.788-.753.785.785 0 00-.789.752l-.001 15.904A2.037 2.037 0 0113.441 22a2.037 2.037 0 01-2.048-2.026V18.04c0-.356.292-.645.652-.645.36 0 .652.289.652.645v1.934c0 .263.142.506.372.638.23.131.514.131.744 0a.734.734 0 00.372-.638V4.07c0-1.143.937-2.07 2.093-2.07zm-5.674 0c1.156 0 2.093.927 2.093 2.07v11.523a.648.648 0 01-.652.645.648.648 0 01-.652-.645V4.07a.785.785 0 00-.789-.78.785.785 0 00-.789.78v14.013a2.06 2.06 0 01-2.07 2.048 2.06 2.06 0 01-2.071-2.048V9.1a.762.762 0 00-.766-.758.762.762 0 00-.766.758v3.8a2.06 2.06 0 01-2.071 2.049A2.06 2.06 0 010 12.9v-1.378c0-.357.292-.646.652-.646.36 0 .653.29.653.646V12.9c0 .418.343.757.766.757s.766-.339.766-.757V9.099a2.06 2.06 0 012.07-2.048 2.06 2.06 0 012.071 2.048v8.984c0 .419.343.758.767.758.423 0 .766-.339.766-.758V4.07c0-1.143.937-2.07 2.093-2.07z" fill="url(#weeco-minimax-a)" fill-rule="nonzero"></path></g>`)
	glmBadge      = brandBadge(`<defs><linearGradient id="weeco-glm-a" x1="-18.756%" x2="70.894%" y1="49.371%" y2="90.944%"><stop offset="0%" stop-color="#504AF4"></stop><stop offset="100%" stop-color="#3485FF"></stop></linearGradient></defs><g transform="translate(2 2) scale(0.5)"><path d="M9.917 2c4.906 0 10.178 3.947 8.93 10.58-.014.07-.037.14-.057.21l-.003-.277c-.083-3-1.534-8.934-8.87-8.934-3.393 0-8.137 3.054-7.93 8.158-.04 4.778 3.555 8.4 7.95 8.332l.073-.001c1.2-.033 2.763-.429 3.1-1.657.063-.031.26.534.268.598.048.256.112.369.192.34.981-.348 2.286-1.222 1.952-2.38-.176-.61-1.775-.147-1.921-.347.418-.979 2.234-.926 3.153-.716.443.102.657.38 1.012.442.29.052.981-.2.96.242-1.5 3.042-4.893 5.41-8.808 5.41C3.654 22 0 16.574 0 11.737 0 5.947 4.959 2 9.917 2zM9.9 5.3c.484 0 1.125.225 1.38.585 3.669.145 4.313 2.686 4.694 5.444.255 1.838.315 2.3.182 1.387l.083.59c.068.448.554.737.982.516.144-.075.254-.231.328-.47a.2.2 0 01.258-.13l.625.22a.2.2 0 01.124.238 2.172 2.172 0 01-.51.92c-.878.917-2.757.664-3.08-.62-.14-.554-.055-.626-.345-1.242-.292-.621-1.238-.709-1.69-.295-.345.315-.407.805-.406 1.282L12.6 15.9a.9.9 0 01-.9.9h-1.4a.9.9 0 01-.9-.9v-.65a1.15 1.15 0 10-2.3 0v.65a.9.9 0 01-.9.9H4.8a.9.9 0 01-.9-.9l.035-3.239c.012-1.884.356-3.658 2.47-4.134.2-.045.252.13.29.342.025.154.043.252.053.294.701 3.058 1.75 4.299 3.144 3.722l.66-.331.254-.13c.158-.082.25-.131.276-.15.012-.01-.165-.206-.407-.464l-1.012-1.067a8.925 8.925 0 01-.199-.216c-.047-.034-.116.068-.208.306-.074.157-.251.252-.272.326-.013.058.108.298.362.72.164.288.22.508-.31.343-1.04-.8-1.518-2.273-1.684-3.725-.004-.035-.162-1.913-.162-1.913a1.2 1.2 0 011.113-1.281L9.9 5.3zm12.994 8.68c.037.697-.403.704-1.213.591l-1.783-.276c-.265-.053-.385-.099-.313-.147.47-.315 3.268-.93 3.31-.168zm-.915-.083l-.926.042c-.85.077-1.452.24.338.336l.103.003c.815.012 1.264-.359.485-.381zm1.667-3.601h.01c.79.398.067 1.03-.65 1.393-.14.07-.491.176-1.052.315-.241.04-.457.092-.333.16l.01.005c1.952.958-3.123 1.534-2.495 1.285l.38-.148c.68-.266 1.614-.682 1.666-1.337.038-.48 1.253-.442 1.493-.968.048-.106 0-.236-.144-.389-.05-.047-.094-.094-.107-.148-.073-.305.7-.431 1.222-.168zm-2.568-.474c-.135 1.198-2.479 4.192-1.949 2.863l.017-.042c.298-.717.376-2.221 1.337-3.221.25-.26.636.035.595.4zm-7.976-.253c.02-.694 1.002-.968 1.346-.347.01-1.274-1.941-.768-1.346.347z" fill="url(#weeco-glm-a)" fill-rule="evenodd"></path></g>`)
	openAIBadge   = brandBadge(`<g transform="translate(2 2) scale(0.5)"><path d="M9.205 8.658v-2.26c0-.19.072-.333.238-.428l4.543-2.616c.619-.357 1.356-.523 2.117-.523 2.854 0 4.662 2.212 4.662 4.566 0 .167 0 .357-.024.547l-4.71-2.759a.797.797 0 00-.856 0l-5.97 3.473zm10.609 8.8V12.06c0-.333-.143-.57-.429-.737l-5.97-3.473 1.95-1.118a.433.433 0 01.476 0l4.543 2.617c1.309.76 2.189 2.378 2.189 3.948 0 1.808-1.07 3.473-2.76 4.163zM7.802 12.703l-1.95-1.142c-.167-.095-.239-.238-.239-.428V5.899c0-2.545 1.95-4.472 4.591-4.472 1 0 1.927.333 2.712.928L8.23 5.067c-.285.166-.428.404-.428.737v6.898zM12 15.128l-2.795-1.57v-3.33L12 8.658l2.795 1.57v3.33L12 15.128zm1.796 7.23c-1 0-1.927-.332-2.712-.927l4.686-2.712c.285-.166.428-.404.428-.737v-6.898l1.974 1.142c.167.095.238.238.238.428v5.233c0 2.545-1.974 4.472-4.614 4.472zm-5.637-5.303l-4.544-2.617c-1.308-.761-2.188-2.378-2.188-3.948A4.482 4.482 0 014.21 6.327v5.423c0 .333.143.571.428.738l5.947 3.449-1.95 1.118a.432.432 0 01-.476 0zm-.262 3.9c-2.688 0-4.662-2.021-4.662-4.519 0-.19.024-.38.047-.57l4.686 2.71c.286.167.571.167.856 0l5.97-3.448v2.26c0 .19-.07.333-.237.428l-4.543 2.616c-.619.357-1.356.523-2.117.523zm5.899 2.83a5.947 5.947 0 005.827-4.756C22.287 18.339 24 15.84 24 13.296c0-1.665-.713-3.282-1.998-4.448.119-.5.19-.999.19-1.498 0-3.401-2.759-5.947-5.946-5.947-.642 0-1.26.095-1.88.31A5.962 5.962 0 0010.205 0a5.947 5.947 0 00-5.827 4.757C1.713 5.447 0 7.945 0 10.49c0 1.666.713 3.283 1.998 4.448-.119.5-.19 1-.19 1.499 0 3.401 2.759 5.946 5.946 5.946.642 0 1.26-.095 1.88-.309a5.96 5.96 0 004.162 1.713z" fill="#0D0D0D" fill-rule="evenodd"></path></g>`)
	// routingBadge marks a routing group: one request, split by difficulty.
	// It is not a vendor, so it does not reuse one.
	routingBadge = memberBadge("#C2410C", `<g transform="translate(2 2) scale(0.5)" fill="none" stroke="#FFFFFF" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 12h5.5c2.5 0 4-5 8.5-5H21"/><path d="M2.5 12h5.5c2.5 0 4 5 8.5 5H21"/><circle cx="21" cy="7" r="1.8" fill="#FFFFFF" stroke="none"/><circle cx="21" cy="17" r="1.8" fill="#FFFFFF" stroke="none"/></g>`)
	// autoBadge is the CLI's own default model: a sparkle rather than a
	// vendor, because the Agent decides which model that is.
	autoBadge = memberBadge("#6E6E73", `<path d="M7 3.2l1.1 3.1 3.1 1.1-3.1 1.1L7 11.6 5.9 8.5 2.8 7.4l3.1-1.1z" fill="#FFFFFF"/><path d="M11.8 3.4l.4 1.2 1.2.4-1.2.4-.4 1.2-.4-1.2-1.2-.4 1.2-.4z" fill="#FFFFFF"/>`)
	// customBadge is a model the list does not know: a box, for a value
	// that is still just a name.
	customBadge = memberBadge("#6E6E73", `<g fill="none" stroke="#FFFFFF" stroke-width="1.2" stroke-linejoin="round"><path d="M8 2.9 12.4 5.4v5.2L8 13.1 3.6 10.6V5.4z"/><path d="M8 2.9v5.2M12.4 5.4 8 8.1 3.6 5.4"/></g>`)
)

func memberBadge(fill, glyph string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="` + fill + `"/>` + glyph + `</svg>`))
}

// brandBadge puts a vendor's own mark on a light rounded tile, the way a
// menu in a Mac app shows a model's vendor.
func brandBadge(glyph string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="#FFFFFF"/><rect x="0.5" y="0.5" width="15" height="15" rx="3.5" fill="none" stroke="#E2E2E8"/>` + glyph + `</svg>`))
}

// agentBadge is the mark of an Agent, as the editor names it.
func agentBadge(name string) *ui.SVG {
	switch name {
	case "Claude":
		return claudeBadge
	case "Codex":
		return codexBadge
	case "Pi":
		return piBadge
	case "OMP":
		return ompBadge
	}
	return customBadge
}

// agentMark is the tile a row shows for an Agent: its official mark for the
// four Agents this build knows, and a deterministic colored initial for one
// a newer report names, so a longer list stays readable.
func agentMark(name string, size float32) ui.Element {
	switch name {
	case "Claude", "Codex", "Pi", "OMP":
		return ui.Image(agentBadge(name)).Style(s.Width(size), s.Height(size), s.NoShrink(true))
	}
	initial := "?"
	if runes := []rune(strings.TrimSpace(name)); len(runes) > 0 {
		initial = strings.ToUpper(string(runes[0]))
	}
	return ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(size*0.25), s.NoShrink(true),
		s.Background(initialTileColor(name)), s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Text(initial).Style(
			s.FontSize(size*0.46), s.FontWeight(s.Semibold),
			s.TextColor(s.RGB(255, 255, 255)), s.NoWrap(true),
		)
	})
}

// initialTileColor spreads extension Agents over a small fixed palette; the
// color identifies the row, it is not a vendor's brand.
func initialTileColor(name string) s.Color {
	palette := []s.Color{
		s.Hex("#3B6FD4"), s.Hex("#2F8F6B"), s.Hex("#B8622A"),
		s.Hex("#7A52C7"), s.Hex("#2C7F8F"), s.Hex("#A94A73"),
	}
	var h uint32 = 2166136261
	for _, r := range name {
		h ^= uint32(r)
		h *= 16777619
	}
	return palette[int(h)%len(palette)]
}

// modelBadge is the mark of the vendor a model comes from. Magpie selectors
// carry the vendor in the value (deepseek/…, minimax-cn/…, zcode/GLM-…), and
// its routing groups name the underlying model, so the value is enough to
// identify both. A model the lists do not know still gets the neutral box, so
// the row never loses its icon as the user types.
func modelBadge(model string) *ui.SVG {
	model = strings.ToLower(strings.TrimSpace(model))
	switch {
	case model == "":
		return autoBadge
	case isClaudeModel(model):
		return claudeBadge
	case strings.Contains(model, "deepseek"):
		return deepseekBadge
	case strings.Contains(model, "minimax"):
		return minimaxBadge
	case strings.Contains(model, "gemini"):
		return geminiBadge
	case strings.Contains(model, "glm"), strings.Contains(model, "zhipu"), strings.HasPrefix(model, "zcode/"):
		return glmBadge
	case isOpenAIModel(model):
		return openAIBadge
	case strings.HasPrefix(model, "omp-"):
		return ompBadge
	case strings.HasPrefix(model, "group/"), strings.HasPrefix(model, "auto/"):
		return routingBadge
	}
	return customBadge
}

func isClaudeModel(model string) bool {
	if strings.HasPrefix(model, "claude-") || strings.HasPrefix(model, "anthropic/") {
		return true
	}
	for _, prefix := range []string{"sonnet", "opus", "haiku", "fable", "best"} {
		if model == prefix || strings.HasPrefix(model, prefix+"[") || strings.HasPrefix(model, prefix+"-") || strings.HasPrefix(model, prefix+"plan") {
			return true
		}
	}
	return false
}

func isOpenAIModel(model string) bool {
	for _, prefix := range []string{"gpt-", "codex/", "codex-", "openai/"} {
		if strings.HasPrefix(model, prefix) {
			return true
		}
	}
	// Magpie routing groups keep the underlying model in the selector
	// (auto/gpt-6-luna), so the vendor is not only at the start.
	if strings.Contains(model, "gpt-") {
		return true
	}
	for _, prefix := range []string{"o1", "o3", "o4"} {
		if model == prefix || strings.HasPrefix(model, prefix+"-") {
			return true
		}
	}
	return false
}

// menuIcons caches the bitmap MyGo makes of a badge for a drawn menu, as
// the docs ask: once, not each time the menu opens.
var (
	menuIconsMu sync.Mutex
	menuIcons   = map[*ui.SVG]*mygo.MenuIcon{}
)

func menuIconFor(svg *ui.SVG) *mygo.MenuIcon {
	menuIconsMu.Lock()
	defer menuIconsMu.Unlock()
	if icon := menuIcons[svg]; icon != nil {
		return icon
	}
	icon, err := mygo.NewMenuIconSVG(svg, false)
	if err != nil {
		return nil
	}
	menuIcons[svg] = icon
	return icon
}
