/* Weeco desktop v2 — interactive prototype logic.
   Everything is in-memory; nothing reads or writes ~/.weeco. */
(() => {
  'use strict';

  const BADGES = {"claudeBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#F4F1EA\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#DCD6C9\"/><g transform=\"translate(2 2) scale(0.5)\"><path d=\"M4.709 15.955l4.72-2.647.08-.23-.08-.128H9.2l-.79-.048-2.698-.073-2.339-.097-2.266-.122-.571-.121L0 11.784l.055-.352.48-.321.686.06 1.52.103 2.278.158 1.652.097 2.449.255h.389l.055-.157-.134-.098-.103-.097-2.358-1.596-2.552-1.688-1.336-.972-.724-.491-.364-.462-.158-1.008.656-.722.881.06.225.061.893.686 1.908 1.476 2.491 1.833.365.304.145-.103.019-.073-.164-.274-1.355-2.446-1.446-2.49-.644-1.032-.17-.619a2.97 2.97 0 01-.104-.729L6.283.134 6.696 0l.996.134.42.364.62 1.414 1.002 2.229 1.555 3.03.456.898.243.832.091.255h.158V9.01l.128-1.706.237-2.095.23-2.695.08-.76.376-.91.747-.492.584.28.48.685-.067.444-.286 1.851-.559 2.903-.364 1.942h.212l.243-.242.985-1.306 1.652-2.064.73-.82.85-.904.547-.431h1.033l.76 1.129-.34 1.166-1.064 1.347-.881 1.142-1.264 1.7-.79 1.36.073.11.188-.02 2.856-.606 1.543-.28 1.841-.315.833.388.091.395-.328.807-1.969.486-2.309.462-3.439.813-.042.03.049.061 1.549.146.662.036h1.622l3.02.225.79.522.474.638-.079.485-1.215.62-1.64-.389-3.829-.91-1.312-.329h-.182v.11l1.093 1.068 2.006 1.81 2.509 2.33.127.578-.322.455-.34-.049-2.205-1.657-.851-.747-1.926-1.62h-.128v.17l.444.649 2.345 3.521.122 1.08-.17.353-.608.213-.668-.122-1.374-1.925-1.415-2.167-1.143-1.943-.14.08-.674 7.254-.316.37-.729.28-.607-.461-.322-.747.322-1.476.389-1.924.315-1.53.286-1.9.17-.632-.012-.042-.14.018-1.434 1.967-2.18 2.945-1.726 1.845-.414.164-.717-.37.067-.662.401-.589 2.388-3.036 1.44-1.882.93-1.086-.006-.158h-.055L4.132 18.56l-1.13.146-.487-.456.061-.746.231-.243 1.908-1.312-.006.006z\" fill=\"#D97757\"/></g></svg>", "codexBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><g transform=\"scale(0.6666667)\"><path d=\"M19.503 0H4.496A4.496 4.496 0 000 4.496v15.007A4.496 4.496 0 004.496 24h15.007A4.496 4.496 0 0024 19.503V4.496A4.496 4.496 0 0019.503 0z\" fill=\"#FFFFFF\"/><path d=\"M9.064 3.344a4.578 4.578 0 012.285-.312c1 .115 1.891.54 2.673 1.275.01.01.024.017.037.021a.09.09 0 00.043 0 4.55 4.55 0 013.046.275l.047.022.116.057a4.581 4.581 0 012.188 2.399c.209.51.313 1.041.315 1.595a4.24 4.24 0 01-.134 1.223.123.123 0 00.03.115c.594.607.988 1.33 1.183 2.17.289 1.425-.007 2.71-.887 3.854l-.136.166a4.548 4.548 0 01-2.201 1.388.123.123 0 00-.081.076c-.191.551-.383 1.023-.74 1.494-.9 1.187-2.222 1.846-3.711 1.838-1.187-.006-2.239-.44-3.157-1.302a.107.107 0 00-.105-.024c-.388.125-.78.143-1.204.138a4.441 4.441 0 01-1.945-.466 4.544 4.544 0 01-1.61-1.335c-.152-.202-.303-.392-.414-.617a5.81 5.81 0 01-.37-.961 4.582 4.582 0 01-.014-2.298.124.124 0 00.006-.056.085.085 0 00-.027-.048 4.467 4.467 0 01-1.034-1.651 3.896 3.896 0 01-.251-1.192 5.189 5.189 0 01.141-1.6c.337-1.112.982-1.985 1.933-2.618.212-.141.413-.251.601-.33.215-.089.43-.164.646-.227a.098.098 0 00.065-.066 4.51 4.51 0 01.829-1.615 4.535 4.535 0 011.837-1.388zm3.482 10.565a.637.637 0 000 1.272h3.636a.637.637 0 100-1.272h-3.636zM8.462 9.23a.637.637 0 00-1.106.631l1.272 2.224-1.266 2.136a.636.636 0 101.095.649l1.454-2.455a.636.636 0 00.005-.64L8.462 9.23z\" fill=\"url(#codex-gradient)\"/><defs><linearGradient gradientUnits=\"userSpaceOnUse\" id=\"codex-gradient\" x1=\"12\" x2=\"12\" y1=\"3\" y2=\"21\"><stop stop-color=\"#B1A7FF\"/><stop offset=\".5\" stop-color=\"#7A9DFF\"/><stop offset=\"1\" stop-color=\"#3941FF\"/></linearGradient></defs></g><rect x=\"0.4\" y=\"0.4\" width=\"15.2\" height=\"15.2\" rx=\"3\" fill=\"none\" stroke=\"#E2E2E8\" stroke-width=\"0.8\"/></svg>", "piBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#FFFFFF\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#E2E2E8\"/><g transform=\"scale(0.02)\"><path fill=\"#F09082\" d=\"M165.29 165.29H517.36V400H400V282.65H165.29Z\"/><path fill=\"#4D9ABF\" d=\"M165.29 282.65H282.65V400H400V517.36H282.65V634.72H165.29Z\"/><path fill=\"#F1BE58\" d=\"M517.36 400H634.72V634.72H517.36Z\"/></g></svg>", "ompBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#111111\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#333333\"/><g transform=\"translate(1.5 3.2) scale(0.1083333)\"><rect x=\"10\" y=\"8\" width=\"100\" height=\"12\" rx=\"2\" fill=\"#FAFAFA\"/><rect x=\"25\" y=\"20\" width=\"12\" height=\"62\" rx=\"2\" fill=\"#FAFAFA\"/><rect x=\"75\" y=\"20\" width=\"12\" height=\"45\" rx=\"2\" fill=\"#FAFAFA\"/><rect x=\"71\" y=\"55\" width=\"20\" height=\"16\" rx=\"3\" fill=\"#F97316\"/><rect x=\"76\" y=\"59\" width=\"3\" height=\"8\" rx=\"1\" fill=\"#0D0D0D\"/><rect x=\"82\" y=\"59\" width=\"3\" height=\"8\" rx=\"1\" fill=\"#0D0D0D\"/><circle cx=\"18\" cy=\"14\" r=\"2\" fill=\"#FAFAFA\" opacity=\"0.8\"/><circle cx=\"102\" cy=\"14\" r=\"2\" fill=\"#FAFAFA\" opacity=\"0.8\"/></g></svg>", "deepseekBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#FFFFFF\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#E2E2E8\"/><g transform=\"translate(2 2) scale(0.5)\"><path d=\"M23.748 4.482c-.254-.124-.364.113-.512.234-.051.039-.094.09-.137.136-.372.397-.806.657-1.373.626-.829-.046-1.537.214-2.163.848-.133-.782-.575-1.248-1.247-1.548-.352-.156-.708-.311-.955-.65-.172-.241-.219-.51-.305-.774-.055-.16-.11-.323-.293-.35-.2-.031-.278.136-.356.276-.313.572-.434 1.202-.422 1.84.027 1.436.633 2.58 1.838 3.393.137.093.172.187.129.323-.082.28-.18.552-.266.833-.055.179-.137.217-.329.14a5.526 5.526 0 01-1.736-1.18c-.857-.828-1.631-1.742-2.597-2.458a11.365 11.365 0 00-.689-.471c-.985-.957.13-1.743.388-1.836.27-.098.093-.432-.779-.428-.872.004-1.67.295-2.687.684a3.055 3.055 0 01-.465.137 9.597 9.597 0 00-2.883-.102c-1.885.21-3.39 1.102-4.497 2.623C.082 8.606-.231 10.684.152 12.85c.403 2.284 1.569 4.175 3.36 5.653 1.858 1.533 3.997 2.284 6.438 2.14 1.482-.085 3.133-.284 4.994-1.86.47.234.962.327 1.78.397.63.059 1.236-.03 1.705-.128.735-.156.684-.837.419-.961-2.155-1.004-1.682-.595-2.113-.926 1.096-1.296 2.746-2.642 3.392-7.003.05-.347.007-.565 0-.845-.004-.17.035-.237.23-.256a4.173 4.173 0 001.545-.475c1.396-.763 1.96-2.015 2.093-3.517.02-.23-.004-.467-.247-.588zM11.581 18c-2.089-1.642-3.102-2.183-3.52-2.16-.392.024-.321.471-.235.763.09.288.207.486.371.739.114.167.192.416-.113.603-.673.416-1.842-.14-1.897-.167-1.361-.802-2.5-1.86-3.301-3.307-.774-1.393-1.224-2.887-1.298-4.482-.02-.386.093-.522.477-.592a4.696 4.696 0 011.529-.039c2.132.312 3.946 1.265 5.468 2.774.868.86 1.525 1.887 2.202 2.891.72 1.066 1.494 2.082 2.48 2.914.348.292.625.514.891.677-.802.09-2.14.11-3.054-.614zm1-6.44a.306.306 0 01.415-.287.302.302 0 01.2.288.306.306 0 01-.31.307.303.303 0 01-.304-.308zm3.11 1.596c-.2.081-.399.151-.59.16a1.245 1.245 0 01-.798-.254c-.274-.23-.47-.358-.552-.758a1.73 1.73 0 01.016-.588c.07-.327-.008-.537-.239-.727-.187-.156-.426-.199-.688-.199a.559.559 0 01-.254-.078c-.11-.054-.2-.19-.114-.358.028-.054.16-.186.192-.21.356-.202.767-.136 1.146.016.352.144.618.408 1.001.782.391.451.462.576.685.914.176.265.336.537.445.848.067.195-.019.354-.25.452z\" fill=\"#4D6BFE\"></path></g></svg>", "geminiBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#FFFFFF\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#E2E2E8\"/><defs><linearGradient gradientUnits=\"userSpaceOnUse\" id=\"weeco-gemini-a\" x1=\"7\" x2=\"11\" y1=\"15.5\" y2=\"12\"><stop stop-color=\"#08B962\"></stop><stop offset=\"1\" stop-color=\"#08B962\" stop-opacity=\"0\"></stop></linearGradient><linearGradient gradientUnits=\"userSpaceOnUse\" id=\"weeco-gemini-b\" x1=\"8\" x2=\"11.5\" y1=\"5.5\" y2=\"11\"><stop stop-color=\"#F94543\"></stop><stop offset=\"1\" stop-color=\"#F94543\" stop-opacity=\"0\"></stop></linearGradient><linearGradient gradientUnits=\"userSpaceOnUse\" id=\"weeco-gemini-c\" x1=\"3.5\" x2=\"17.5\" y1=\"13.5\" y2=\"12\"><stop stop-color=\"#FABC12\"></stop><stop offset=\".46\" stop-color=\"#FABC12\" stop-opacity=\"0\"></stop></linearGradient></defs><g transform=\"translate(2 2) scale(0.5)\"><path d=\"M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z\" fill=\"#3186FF\"></path><path d=\"M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z\" fill=\"url(#weeco-gemini-a)\"></path><path d=\"M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z\" fill=\"url(#weeco-gemini-b)\"></path><path d=\"M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z\" fill=\"url(#weeco-gemini-c)\"></path></g></svg>", "minimaxBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#FFFFFF\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#E2E2E8\"/><defs><linearGradient id=\"weeco-minimax-a\" x1=\"0%\" x2=\"100.182%\" y1=\"50.057%\" y2=\"50.057%\"><stop offset=\"0%\" stop-color=\"#E2167E\"></stop><stop offset=\"100%\" stop-color=\"#FE603C\"></stop></linearGradient></defs><g transform=\"translate(2 2) scale(0.5)\"><path d=\"M16.278 2c1.156 0 2.093.927 2.093 2.07v12.501a.74.74 0 00.744.709.74.74 0 00.743-.709V9.099a2.06 2.06 0 012.071-2.049A2.06 2.06 0 0124 9.1v6.561a.649.649 0 01-.652.645.649.649 0 01-.653-.645V9.1a.762.762 0 00-.766-.758.762.762 0 00-.766.758v7.472a2.037 2.037 0 01-2.048 2.026 2.037 2.037 0 01-2.048-2.026v-12.5a.785.785 0 00-.788-.753.785.785 0 00-.789.752l-.001 15.904A2.037 2.037 0 0113.441 22a2.037 2.037 0 01-2.048-2.026V18.04c0-.356.292-.645.652-.645.36 0 .652.289.652.645v1.934c0 .263.142.506.372.638.23.131.514.131.744 0a.734.734 0 00.372-.638V4.07c0-1.143.937-2.07 2.093-2.07zm-5.674 0c1.156 0 2.093.927 2.093 2.07v11.523a.648.648 0 01-.652.645.648.648 0 01-.652-.645V4.07a.785.785 0 00-.789-.78.785.785 0 00-.789.78v14.013a2.06 2.06 0 01-2.07 2.048 2.06 2.06 0 01-2.071-2.048V9.1a.762.762 0 00-.766-.758.762.762 0 00-.766.758v3.8a2.06 2.06 0 01-2.071 2.049A2.06 2.06 0 010 12.9v-1.378c0-.357.292-.646.652-.646.36 0 .653.29.653.646V12.9c0 .418.343.757.766.757s.766-.339.766-.757V9.099a2.06 2.06 0 012.07-2.048 2.06 2.06 0 012.071 2.048v8.984c0 .419.343.758.767.758.423 0 .766-.339.766-.758V4.07c0-1.143.937-2.07 2.093-2.07z\" fill=\"url(#weeco-minimax-a)\" fill-rule=\"nonzero\"></path></g></svg>", "glmBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#FFFFFF\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#E2E2E8\"/><defs><linearGradient id=\"weeco-glm-a\" x1=\"-18.756%\" x2=\"70.894%\" y1=\"49.371%\" y2=\"90.944%\"><stop offset=\"0%\" stop-color=\"#504AF4\"></stop><stop offset=\"100%\" stop-color=\"#3485FF\"></stop></linearGradient></defs><g transform=\"translate(2 2) scale(0.5)\"><path d=\"M9.917 2c4.906 0 10.178 3.947 8.93 10.58-.014.07-.037.14-.057.21l-.003-.277c-.083-3-1.534-8.934-8.87-8.934-3.393 0-8.137 3.054-7.93 8.158-.04 4.778 3.555 8.4 7.95 8.332l.073-.001c1.2-.033 2.763-.429 3.1-1.657.063-.031.26.534.268.598.048.256.112.369.192.34.981-.348 2.286-1.222 1.952-2.38-.176-.61-1.775-.147-1.921-.347.418-.979 2.234-.926 3.153-.716.443.102.657.38 1.012.442.29.052.981-.2.96.242-1.5 3.042-4.893 5.41-8.808 5.41C3.654 22 0 16.574 0 11.737 0 5.947 4.959 2 9.917 2zM9.9 5.3c.484 0 1.125.225 1.38.585 3.669.145 4.313 2.686 4.694 5.444.255 1.838.315 2.3.182 1.387l.083.59c.068.448.554.737.982.516.144-.075.254-.231.328-.47a.2.2 0 01.258-.13l.625.22a.2.2 0 01.124.238 2.172 2.172 0 01-.51.92c-.878.917-2.757.664-3.08-.62-.14-.554-.055-.626-.345-1.242-.292-.621-1.238-.709-1.69-.295-.345.315-.407.805-.406 1.282L12.6 15.9a.9.9 0 01-.9.9h-1.4a.9.9 0 01-.9-.9v-.65a1.15 1.15 0 10-2.3 0v.65a.9.9 0 01-.9.9H4.8a.9.9 0 01-.9-.9l.035-3.239c.012-1.884.356-3.658 2.47-4.134.2-.045.252.13.29.342.025.154.043.252.053.294.701 3.058 1.75 4.299 3.144 3.722l.66-.331.254-.13c.158-.082.25-.131.276-.15.012-.01-.165-.206-.407-.464l-1.012-1.067a8.925 8.925 0 01-.199-.216c-.047-.034-.116.068-.208.306-.074.157-.251.252-.272.326-.013.058.108.298.362.72.164.288.22.508-.31.343-1.04-.8-1.518-2.273-1.684-3.725-.004-.035-.162-1.913-.162-1.913a1.2 1.2 0 011.113-1.281L9.9 5.3zm12.994 8.68c.037.697-.403.704-1.213.591l-1.783-.276c-.265-.053-.385-.099-.313-.147.47-.315 3.268-.93 3.31-.168zm-.915-.083l-.926.042c-.85.077-1.452.24.338.336l.103.003c.815.012 1.264-.359.485-.381zm1.667-3.601h.01c.79.398.067 1.03-.65 1.393-.14.07-.491.176-1.052.315-.241.04-.457.092-.333.16l.01.005c1.952.958-3.123 1.534-2.495 1.285l.38-.148c.68-.266 1.614-.682 1.666-1.337.038-.48 1.253-.442 1.493-.968.048-.106 0-.236-.144-.389-.05-.047-.094-.094-.107-.148-.073-.305.7-.431 1.222-.168zm-2.568-.474c-.135 1.198-2.479 4.192-1.949 2.863l.017-.042c.298-.717.376-2.221 1.337-3.221.25-.26.636.035.595.4zm-7.976-.253c.02-.694 1.002-.968 1.346-.347.01-1.274-1.941-.768-1.346.347z\" fill=\"url(#weeco-glm-a)\" fill-rule=\"evenodd\"></path></g></svg>", "openAIBadge": "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 16 16\"><rect width=\"16\" height=\"16\" rx=\"4\" fill=\"#FFFFFF\"/><rect x=\"0.5\" y=\"0.5\" width=\"15\" height=\"15\" rx=\"3.5\" fill=\"none\" stroke=\"#E2E2E8\"/><g transform=\"translate(2 2) scale(0.5)\"><path d=\"M9.205 8.658v-2.26c0-.19.072-.333.238-.428l4.543-2.616c.619-.357 1.356-.523 2.117-.523 2.854 0 4.662 2.212 4.662 4.566 0 .167 0 .357-.024.547l-4.71-2.759a.797.797 0 00-.856 0l-5.97 3.473zm10.609 8.8V12.06c0-.333-.143-.57-.429-.737l-5.97-3.473 1.95-1.118a.433.433 0 01.476 0l4.543 2.617c1.309.76 2.189 2.378 2.189 3.948 0 1.808-1.07 3.473-2.76 4.163zM7.802 12.703l-1.95-1.142c-.167-.095-.239-.238-.239-.428V5.899c0-2.545 1.95-4.472 4.591-4.472 1 0 1.927.333 2.712.928L8.23 5.067c-.285.166-.428.404-.428.737v6.898zM12 15.128l-2.795-1.57v-3.33L12 8.658l2.795 1.57v3.33L12 15.128zm1.796 7.23c-1 0-1.927-.332-2.712-.927l4.686-2.712c.285-.166.428-.404.428-.737v-6.898l1.974 1.142c.167.095.238.238.238.428v5.233c0 2.545-1.974 4.472-4.614 4.472zm-5.637-5.303l-4.544-2.617c-1.308-.761-2.188-2.378-2.188-3.948A4.482 4.482 0 014.21 6.327v5.423c0 .333.143.571.428.738l5.947 3.449-1.95 1.118a.432.432 0 01-.476 0zm-.262 3.9c-2.688 0-4.662-2.021-4.662-4.519 0-.19.024-.38.047-.57l4.686 2.71c.286.167.571.167.856 0l5.97-3.448v2.26c0 .19-.07.333-.237.428l-4.543 2.616c-.619.357-1.356.523-2.117.523zm5.899 2.83a5.947 5.947 0 005.827-4.756C22.287 18.339 24 15.84 24 13.296c0-1.665-.713-3.282-1.998-4.448.119-.5.19-.999.19-1.498 0-3.401-2.759-5.947-5.946-5.947-.642 0-1.26.095-1.88.31A5.962 5.962 0 0010.205 0a5.947 5.947 0 00-5.827 4.757C1.713 5.447 0 7.945 0 10.49c0 1.666.713 3.283 1.998 4.448-.119.5-.19 1-.19 1.499 0 3.401 2.759 5.946 5.946 5.946.642 0 1.26-.095 1.88-.309a5.96 5.96 0 004.162 1.713z\" fill=\"#0D0D0D\" fill-rule=\"evenodd\"></path></g></svg>"};

  const AGENT_ORDER = ['claude', 'codex', 'pi', 'omp'];
  const AGENT_LABEL = { claude: 'Claude', codex: 'Codex', pi: 'Pi', omp: 'OMP' };
  const AGENT_BADGE = {
    claude: BADGES.claudeBadge, codex: BADGES.codexBadge,
    pi: BADGES.piBadge, omp: BADGES.ompBadge,
  };

  const AGENT_MODELS = {
    claude: ['默认', 'opus', 'sonnet', 'haiku'],
    codex: ['默认', 'gpt-5-codex', 'gpt-5', 'o4-mini'],
    pi: ['默认', 'anthropic/claude-sonnet-4-5', 'openai/gpt-5', 'google/gemini-3-pro'],
    omp: ['默认', 'anthropic/claude-sonnet-4-5', 'zai/glm-4.6', 'minimax/minimax-m2'],
  };
  const AGENT_EFFORTS = {
    claude: ['无', '低', '中', '高', '极高', '最高'],
    codex: ['无', '低', '中', '高'],
    pi: ['无', '低', '中', '高', '极高'],
    omp: ['无', '低', '中', '高', '极高', '最高'],
  };

  const LEVELS = [
    { id: 'senior', name: '高级', scene: '复杂 · 跨模块', bars: 4 },
    { id: 'mid', name: '常规', scene: '日常 · 单模块', bars: 3, isDefault: true },
    { id: 'junior', name: '轻量', scene: '机械 · 单文件', bars: 2 },
    { id: 'temp', name: '临时', scene: '一次性 · 快速', bars: 1 },
  ];

  const BASE_AGENTS = [
    { id: 'claude', name: 'Claude', version: 'v2.0.30', path: '~/.claude/skills/weeco', installed: true },
    { id: 'codex', name: 'Codex', version: 'v0.60.1', path: '~/.codex/skills/weeco', installed: true },
    { id: 'pi', name: 'Pi', version: 'v0.4.2', path: '~/.pi/agent/skills/weeco', installed: true },
    { id: 'omp', name: 'OMP', installed: false, source: '本机未检测到 CLI' },
  ];

  const EXTRA_AGENTS = [
    { id: 'cursor', name: 'Cursor', version: 'v0.48.2', path: '~/.cursor/skills/weeco', installed: true, letter: 'Cu', color: '#1D1D1F' },
    { id: 'windsurf', name: 'Windsurf', version: 'v1.2.0', path: '~/.windsurf/skills/weeco', installed: true, letter: 'W', color: '#0E7490' },
    { id: 'cline', name: 'Cline', version: 'v3.1.0', path: '~/.cline/skills/weeco', installed: true, letter: 'Cl', color: '#1D4ED8' },
    { id: 'aider', name: 'Aider', version: 'v0.82.1', path: '~/.aider/skills/weeco', installed: true, letter: 'Ai', color: '#7C3AED' },
    { id: 'goose', name: 'Goose', version: 'v1.6.0', path: '~/.goose/skills/weeco', installed: true, letter: 'Go', color: '#4B5563' },
    { id: 'amp', name: 'Amp', version: 'v0.9.0', path: '~/.amp/skills/weeco', installed: true, letter: 'Am', color: '#EA580C' },
    { id: 'roo', name: 'Roo Code', installed: false, source: 'VS Code 扩展', letter: 'Ro', color: '#16A34A' },
    { id: 'opencode', name: 'OpenCode', installed: false, source: '终端编码 Agent', letter: 'O', color: '#0F172A' },
  ];

  const PAGE_LABEL = { overview: '概览', members: '成员', agents: '集成', about: '关于' };
  const THEME_LABEL = { light: '浅色', dark: '深色' };
  const SIZE_LABEL = { sm: '760×580', md: '960×700', lg: '1200×760' };

  const defaultLevels = () => ({
    senior: [
      { agent: 'claude', model: 'opus', effort: '高' },
      { agent: 'codex', model: 'gpt-5-codex', effort: '高' },
    ],
    mid: [
      { agent: 'claude', model: 'sonnet', effort: '中' },
      { agent: 'pi', model: 'anthropic/claude-sonnet-4-5', effort: '中' },
    ],
    junior: [{ agent: 'pi', model: 'gpt-5-mini', effort: '低' }],
    temp: [{ agent: 'omp', model: 'glm-4.6', effort: '无' }],
  });

  const conflictLevels = () => ({
    senior: [
      { agent: 'claude', model: 'opus', effort: '高' },
      { agent: 'claude', model: 'opus', effort: '高' },
    ],
    mid: [
      { agent: 'claude', model: 'sonnet', effort: '中' },
      { agent: 'pi', model: 'anthropic/claude-sonnet-4-5', effort: '中' },
    ],
    junior: [{ agent: 'pi', model: '', effort: '低' }],
    temp: [{ agent: 'omp', model: 'glm-4.6', effort: '无' }],
  });

  const defaultArtist = () => ({ agent: 'codex', model: '默认', effort: '无' });

  const SIMPLE_BADGES = {
    auto: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="#6E6E73"/><path d="M7 3.2l1.1 3.1 3.1 1.1-3.1 1.1L7 11.6 5.9 8.5 2.8 7.4l3.1-1.1z" fill="#FFFFFF"/><path d="M11.8 3.4l.4 1.2 1.2.4-1.2.4-.4 1.2-.4-1.2-1.2-.4 1.2-.4z" fill="#FFFFFF"/></svg>',
    custom: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="4" fill="#6E6E73"/><g fill="none" stroke="#FFFFFF" stroke-width="1.2" stroke-linejoin="round"><path d="M8 2.9 12.4 5.4v5.2L8 13.1 3.6 10.6V5.4z"/><path d="M8 2.9v5.2M12.4 5.4 8 8.1 3.6 5.4"/></g></svg>',
  };

  const STORAGE_KEY = 'weeco.v2.prototype';

  function loadPrefs() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      return raw ? JSON.parse(raw) : {};
    } catch (e) { return {}; }
  }
  const prefs = loadPrefs();
  function savePrefs() {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify({ comicOpen: state.comicOpen }));
    } catch (e) { /* file:// storage may be unavailable */ }
  }

  const state = {
    page: 'overview',
    theme: 'light',
    size: 'md',
    scenario: { overview: 'ok', members: 'default' },
    levels: defaultLevels(),
    artist: defaultArtist(),
    selectedLevel: 'mid',
    levelSwitching: false,
    agentsMode: 4,
    agentFilter: 'all',
    agentQuery: '',
    uninstalledOpen: true,
    comicOpen: prefs.comicOpen !== false,
    switches: {
      claude: true, codex: true, pi: true, cursor: true, windsurf: false,
      cline: true, aider: true, goose: true, amp: true, roo: false, opencode: false,
    },
    history: [],
    savedAt: 0,
    copied: null,
    lastCheck: '12 月 9 日 20:41',
    checking: false,
  };

  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));
  const esc = (s) => String(s).replace(/[&<>"']/g, (c) => (
    { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]
  ));
  const icon = (name, cls = 'icon') => `<svg class="${cls}" aria-hidden="true"><use href="#i-${name}"/></svg>`;
  const badge = (agent, cls = 'agent-badge') => `<span class="${cls}" aria-hidden="true">${AGENT_BADGE[agent] || SIMPLE_BADGES.custom}</span>`;
  const chev = (cls = 'chev') => `<svg class="${cls}" aria-hidden="true"><use href="#i-chev"/></svg>`;

  function modelBadge(model) {
    const m = String(model || '').toLowerCase();
    if (!m || m === '默认') return SIMPLE_BADGES.auto;
    if (/glm/.test(m)) return BADGES.glmBadge;
    if (/gemini/.test(m)) return BADGES.geminiBadge;
    if (/minimax/.test(m)) return BADGES.minimaxBadge;
    if (/deepseek/.test(m)) return BADGES.deepseekBadge;
    if (/gpt|o[134]/.test(m)) return BADGES.openAIBadge;
    if (/claude|opus|sonnet|haiku/.test(m)) return BADGES.claudeBadge;
    return SIMPLE_BADGES.custom;
  }

  function shortModel(model) {
    const m = String(model || '').replace(/^(anthropic|openai|google|zai|minimax)\//, '');
    return m.length > 20 ? m.slice(0, 19) + '…' : m;
  }

  function levelById(id) { return LEVELS.find((l) => l.id === id); }
  function candidateProblem(levelId, index) {
    const list = state.levels[levelId] || [];
    const c = list[index];
    if (!c) return '';
    if (!String(c.model || '').trim()) return '模型不能为空';
    const first = list.findIndex((x) => x.agent === c.agent && x.model === c.model && x.effort === c.effort);
    if (first !== -1 && first !== index) {
      return `与候选 ${first + 1} 重复：${AGENT_LABEL[c.agent]} · ${shortModel(c.model)}`;
    }
    return '';
  }
  function levelProblems(levelId) {
    return (state.levels[levelId] || []).reduce((n, _, i) => n + (candidateProblem(levelId, i) ? 1 : 0), 0);
  }
  function totalProblems() {
    return LEVELS.reduce((n, l) => n + levelProblems(l.id), 0);
  }

  function pushHistory() {
    state.history.push({
      levels: JSON.parse(JSON.stringify(state.levels)),
      artist: { ...state.artist },
    });
    if (state.history.length > 40) state.history.shift();
  }

  function flashSaved() {
    state.savedAt = Date.now();
    clearTimeout(flashSaved._t);
    flashSaved._t = setTimeout(() => { renderToolbarMeta(); }, 1600);
  }

  let toastTimer = 0;
  function toast(message) {
    const el = $('#toast');
    el.textContent = message;
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('show'), 1700);
  }

  async function copyText(text, message = '已复制') {
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(text);
      } else {
        const ta = document.createElement('textarea');
        ta.value = text;
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        ta.remove();
      }
      toast(message);
      return true;
    } catch (e) {
      toast('复制失败，请手动选择');
      return false;
    }
  }

  /* ---------------- shared page helpers ---------------- */

  function octoGlyph(cls = 'octo-fill') {
    return `<svg class="${cls}" viewBox="0 0 24 24" aria-hidden="true"><use href="#octo-mascot"/></svg>`;
  }

  function problemAt(levelId, index) {
    const p = candidateProblem(levelId, index);
    return p ? `候选 ${index + 1} ${p}` : '';
  }

  function levelIssues(levelId) {
    return (state.levels[levelId] || []).reduce((out, _, i) => {
      const text = problemAt(levelId, i);
      if (text) out.push({ index: i, text });
      return out;
    }, []);
  }

  function issueSummary(levelId) {
    const list = levelIssues(levelId);
    if (!list.length) return '';
    return list.length === 1 ? list[0].text : `${list[0].text} · 等 ${list.length} 处`;
  }

  function modelLabel(c) {
    return c && c.model ? shortModel(c.model) : '未填模型';
  }

  function tierHTML(bars) {
    return `<span class="tier" aria-hidden="true">${[1, 2, 3, 4]
      .map((n) => `<i class="${n <= bars ? 'on' : ''}"></i>`).join('')}</span>`;
  }

  function agentsCatalog() {
    return state.agentsMode === 12 ? BASE_AGENTS.concat(EXTRA_AGENTS) : BASE_AGENTS.slice();
  }

  function isAgentEnabled(a) {
    return !!(a && a.installed && state.switches[a.id]);
  }

  function enabledAgents() {
    return agentsCatalog().filter(isAgentEnabled).length;
  }

  function installedAgents() {
    return agentsCatalog().filter((a) => a.installed).length;
  }

  function agentBadgeHTML(a, cls = 'agent-22') {
    if (AGENT_BADGE[a.id]) {
      return `<span class="agent-badge ${cls}" aria-hidden="true">${AGENT_BADGE[a.id]}</span>`;
    }
    return `<span class="letter-badge ${cls}" style="--lb:${a.color}" aria-hidden="true">${a.letter}</span>`;
  }

  function checkTime() {
    const parts = String(state.lastCheck || '').split(' ');
    return parts.length > 1 ? parts[parts.length - 1] : '20:41';
  }

  /* ---------------- overview ---------------- */

  function readinessHTML(blocked) {
    const enabled = enabledAgents();
    const total = agentsCatalog().length;
    const agentChip = `<span class="r-chip" title="${installedAgents()} / ${total} 已安装 · ${enabled} 已启用">${enabled} / ${total} Agent 已启用</span>`;
    const chips = blocked
      ? `<span class="r-chip" title="~/.weeco/config.json · 已加载">全局配置 ${icon('check')}</span>
         <span class="r-chip bad" title="herdr status: server_running=false">Herdr 服务未运行 ${icon('warn')}</span>
         ${agentChip}`
      : `<span class="r-chip" title="~/.weeco/config.json · 已加载">全局配置 ${icon('check')}</span>
         <span class="r-chip" title="v0.14.2 · 协议 3 · 服务已运行">Herdr v0.14.2 ${icon('check')}</span>
         ${agentChip}`;
    return `<div class="readiness ${blocked ? 'is-bad' : ''}">
      <span class="readiness-dot" aria-hidden="true"></span>
      <span class="readiness-title">${blocked ? 'Herdr 未就绪' : '环境就绪'}</span>
      <span class="readiness-sep" aria-hidden="true"></span>
      <div class="readiness-chips">${chips}</div>
      <span class="time">${state.checking ? '检测中…' : checkTime()}</span>
      <button type="button" class="icon-btn ${state.checking ? 'is-spinning' : ''}" data-act="recheck" aria-label="重新检测" title="重新检测">${icon('refresh')}</button>
    </div>`;
  }

  function issueCardHTML() {
    return `<div class="issue-card">
      <span class="issue-glyph" aria-hidden="true">${icon('warn')}</span>
      <div class="issue-main">
        <div class="issue-head">
          <span class="issue-title">Herdr 本地服务未运行</span>
          <span class="issue-tag">阻塞</span>
        </div>
        <p class="issue-desc">weeco 无法创建成员或启动团队。启动服务后重新检测。</p>
        <div class="evidence">
          <code><b>socket</b> ~/.herdr/herdr.sock · connection refused</code>
          <code><b>status</b> server_running: false · installed: true</code>
        </div>
        <div class="issue-actions">
          <div class="fix-cmd">
            <span class="prompt">$</span><code>herdr server start</code>
            <button type="button" class="icon-btn" data-act="copy" data-copy="herdr server start" aria-label="复制修复命令">${icon('copy')}</button>
          </div>
          <button type="button" class="small-btn" data-act="recheck">${icon('refresh')}重新检测</button>
        </div>
      </div>
    </div>`;
  }

  function sceneAgents() {
    return `<div class="act-art">
      ${octoGlyph('octo-fill octo-peek')}
      <span class="toggle-visual" aria-hidden="true"><i class="s1"></i><i class="s2"></i></span>
      <span class="agent-fan" aria-hidden="true">
        <span class="fan-item">${badge('claude')}</span>
        <span class="fan-item">${badge('codex')}</span>
        <span class="fan-item">${badge('pi')}</span>
        <span class="fan-item">${badge('omp')}</span>
      </span>
    </div>`;
  }

  function sceneTerminal() {
    return `<div class="act-art">
      <div class="mini-window" aria-hidden="true">
        <div class="mini-bar"><i></i><i></i><i></i><span class="mini-path">~/my-app</span></div>
        <div class="mini-body">
          <div class="mini-line"><span class="g">▸</span> herdr open .</div>
          <div class="mini-line dim">claude</div>
          <span class="mini-caret"></span>
        </div>
      </div>
    </div>`;
  }

  function sceneTeam() {
    return `<div class="act-art">
      <div class="cmd-visual" aria-hidden="true">
        <span class="prompt">›</span><span class="text">/weeco 重构登录页</span><span class="cmd-caret"></span>
      </div>
      ${octoGlyph('octo-fill octo-peek peek-3')}
      <svg class="tab-link" viewBox="0 0 18 60" aria-hidden="true">
        <path d="M9 2v40" stroke-dasharray="2 3"/><path d="M4 44l5 6 5-6"/>
      </svg>
      <div class="member-tabs" aria-hidden="true">
        <span class="mtab">高级<i class="tdot"></i></span>
        <span class="mtab">常规<i class="tdot"></i></span>
        <span class="mtab">检查<i class="tdot"></i></span>
      </div>
    </div>`;
  }

  function quickstartHTML() {
    const copied = state.copied === 'weeco';
    return `<section class="quickstart" data-open="${state.comicOpen}">
      <div class="qs-open"><div class="qs-open-inner" ${state.comicOpen ? '' : 'inert'}>
        <div class="qs-head">
          <h2>快速上手</h2><span class="hint">3 步开始</span><span class="spacer"></span>
          <button type="button" class="link-btn" data-act="comic-toggle" aria-expanded="${state.comicOpen}">收起 ${icon('chev', 'chev up')}</button>
        </div>
        <div class="canvas">
          <div class="acts">
            <article class="act">
              <div class="act-step">01</div>
              ${sceneAgents()}
              <h3>接入 Agent</h3>
              <p>在集成页打开开关</p>
              <button type="button" class="act-link" data-act="goto-agents">前往集成 ${icon('right')}</button>
            </article>
            <span class="act-connector" aria-hidden="true">
              <svg viewBox="0 0 20 24"><path d="M1 12h14" stroke-dasharray="2 3"/><path d="M12 8l4 4-4 4"/></svg>
            </span>
            <article class="act">
              <div class="act-step">02</div>
              ${sceneTerminal()}
              <h3>打开项目</h3>
              <p>在 Herdr 里打开项目目录</p>
              <span class="act-link-spacer"></span>
            </article>
            <span class="act-connector" aria-hidden="true">
              <svg viewBox="0 0 20 24"><path d="M1 12h14" stroke-dasharray="2 3"/><path d="M12 8l4 4-4 4"/></svg>
            </span>
            <article class="act">
              <div class="act-step">03</div>
              ${sceneTeam()}
              <h3>发送 /weeco</h3>
              <p>输入目标，自动组队</p>
              <button type="button" class="act-link ${copied ? 'is-done' : ''}" data-act="copy-weeco">
                ${icon(copied ? 'check' : 'copy')}${copied ? '已复制' : '复制 /weeco'}
              </button>
            </article>
          </div>
        </div>
      </div></div>
      <div class="qs-shut"><div class="qs-shut-inner" ${state.comicOpen ? 'inert' : ''}>
        <button type="button" class="qs-bar" data-act="comic-toggle" aria-expanded="false">
          <span class="qs-bar-title">快速上手</span>
          <span class="qs-bar-text">3 步开始使用 weeco</span>
          <span class="spacer"></span>
          <span class="expand">展开 ${icon('chev')}</span>
        </button>
      </div></div>
    </section>`;
  }

  function renderOverview() {
    const blocked = state.scenario.overview === 'blocked';
    return `<div class="overview-view ${blocked ? 'is-blocked' : ''}">
      <section class="readiness-block">
        ${readinessHTML(blocked)}
        ${blocked ? issueCardHTML() : ''}
      </section>
      ${quickstartHTML()}
    </div>`;
  }

  /* ---------------- members ---------------- */

  function selectedLevelMeta() {
    return levelById(state.selectedLevel) || LEVELS[1];
  }

  function rankCard(level) {
    const list = state.levels[level.id] || [];
    const first = list[0] || { agent: 'claude', model: '默认', effort: '中' };
    const issues = levelIssues(level.id);
    const active = state.selectedLevel === level.id;
    const extra = Math.max(list.length - 1, 0);
    return `<button type="button" class="rank-card ${active ? 'is-active' : ''} ${issues.length ? 'has-issue' : ''}"
      data-act="select-level" data-level="${level.id}" aria-pressed="${active}" aria-label="编辑${level.name}等级">
      <span class="rank-top">
        <span class="rank-ident">
          <span class="rank-name">${level.name}</span>
          ${tierHTML(level.bars)}
          ${level.isDefault ? '<span class="default-chip">默认</span>' : ''}
        </span>
        <span class="rank-flags">
          ${extra ? `<span class="count-chip">+${extra}</span>` : ''}
          ${issues.length ? `<span class="err-pill" title="${esc(issueSummary(level.id))}"><span class="dot"></span>${issues.length}</span>` : ''}
        </span>
      </span>
      <span class="rank-scene">${level.scene}</span>
      <span class="rank-main">
        ${badge(first.agent, 'badge-26')}
        <span class="rank-text">
          <span class="rank-model" title="${esc(first.model || '未填模型')}">${esc(modelLabel(first))}</span>
          <span class="rank-sub">${AGENT_LABEL[first.agent]} · ${first.effort}</span>
        </span>
      </span>
    </button>`;
  }

  function candidateRow(levelId, c, index, total) {
    const problem = problemAt(levelId, index);
    const attrs = `data-scope="level" data-level="${levelId}" data-index="${index}"`;
    const efforts = AGENT_EFFORTS[c.agent] || [];
    return `<div class="cand-item ${problem ? 'has-problem' : ''}" draggable="true" data-drag-level="${levelId}" data-drag-index="${index}">
      <div class="cand-row">
        <span class="cand-pos"><span class="drag-grip" title="拖动排序">${icon('grip')}</span><span class="pos-text">${index === 0 ? '主选' : '备选'} <b>${index + 1}</b></span></span>
        <button type="button" class="c-agent" data-act="agent-menu" ${attrs} aria-haspopup="menu">
          ${badge(c.agent)}<span class="c-agent-name">${AGENT_LABEL[c.agent]}</span>${chev()}
        </button>
        <div class="c-model">
          <input type="text" value="${esc(c.model)}" spellcheck="false" autocomplete="off" aria-label="模型" data-model-input ${attrs}>
          <button type="button" class="c-clear" data-act="model-clear" ${attrs} aria-label="清除模型" ${c.model && c.model !== '默认' ? '' : 'hidden'}>${icon('x')}</button>
          <button type="button" class="c-drop" data-act="model-menu" ${attrs} aria-label="选择模型" aria-haspopup="listbox">${chev()}</button>
        </div>
        <span class="effort-slot">
          <span class="effort-seg" role="group" aria-label="思考强度">
            ${efforts.map((v) => `<button type="button" class="effort-opt ${v === c.effort ? 'on' : ''}" data-act="effort-pick" ${attrs} data-value="${v}">${v}</button>`).join('')}
          </span>
          <button type="button" class="c-effort" data-act="effort-menu" ${attrs} aria-haspopup="menu">${c.effort}${chev()}</button>
        </span>
        <span class="cand-spacer" aria-hidden="true"></span>
        <span class="cand-actions">
          <button type="button" class="mini-act" data-act="cand-up" data-level="${levelId}" data-index="${index}" aria-label="上移候选" ${index === 0 ? 'disabled' : ''}>${icon('up')}</button>
          <button type="button" class="mini-act" data-act="cand-down" data-level="${levelId}" data-index="${index}" aria-label="下移候选" ${index === total - 1 ? 'disabled' : ''}>${icon('down')}</button>
          <button type="button" class="mini-act danger" data-act="cand-delete" data-level="${levelId}" data-index="${index}" aria-label="删除候选" ${total <= 1 ? 'disabled' : ''}>${icon('trash')}</button>
        </span>
      </div>
      ${problem ? `<div class="cand-problem">${icon('warn')}${esc(problem)}</div>` : ''}
    </div>`;
  }

  function pipelineHTML(level) {
    const list = state.levels[level.id] || [];
    const issues = levelIssues(level.id);
    return `<section class="pipeline-card ${state.levelSwitching ? 'is-switching' : ''}">
      <div class="pipeline-head">
        <span class="pipeline-ident">
          <span class="level-name">${level.name}</span>
          ${tierHTML(level.bars)}
          ${level.isDefault ? '<span class="default-chip">默认</span>' : ''}
        </span>
        <span class="pipeline-scene">${level.scene}</span>
        <span class="spacer"></span>
        ${issues.length ? `<span class="pipeline-issues">${icon('warn')}${issues.length} 处待修正</span>` : ''}
        <button type="button" class="add-candidate" data-act="add-cand" data-level="${level.id}">${icon('plus')}添加备选</button>
      </div>
      <div class="cand-list" data-level="${level.id}">
        ${list.map((c, i) => candidateRow(level.id, c, i, list.length)).join('')}
      </div>
    </section>`;
  }

  function artistBarHTML() {
    const a = state.artist;
    const attrs = 'data-scope="artist"';
    return `<div class="artist-bar">
      <span class="artist-mark" aria-hidden="true">${icon('brush')}</span>
      <span class="artist-copy">
        <span class="artist-name">画师</span>
        <span class="artist-sub">专职插画 · 单候选</span>
      </span>
      <span class="spacer"></span>
      <button type="button" class="c-agent" data-act="agent-menu" ${attrs} aria-haspopup="menu">
        ${badge(a.agent)}<span class="c-agent-name">${AGENT_LABEL[a.agent]}</span>${chev()}
      </button>
      <div class="c-model">
        <input type="text" value="${esc(a.model)}" spellcheck="false" autocomplete="off" aria-label="画师模型" data-model-input ${attrs}>
        <button type="button" class="c-clear" data-act="model-clear" ${attrs} aria-label="清除模型" ${a.model && a.model !== '默认' ? '' : 'hidden'}>${icon('x')}</button>
        <button type="button" class="c-drop" data-act="model-menu" ${attrs} aria-label="选择模型" aria-haspopup="listbox">${chev()}</button>
      </div>
      <button type="button" class="c-effort" data-act="effort-menu" ${attrs} aria-haspopup="menu">${a.effort}${chev()}</button>
    </div>`;
  }

  function renderMembers() {
    const level = selectedLevelMeta();
    const issues = totalProblems();
    return `<div class="members-view">
      <div class="view-eyebrow">
        <span>等级梯队</span><span class="eyebrow-note">4 级 · 按序降级</span>
        <span class="spacer"></span>
        ${issues ? `<span class="eyebrow-note warning">${icon('warn')}${issues} 处待修正</span>` : ''}
      </div>
      <div class="rank-grid">${LEVELS.map(rankCard).join('')}</div>
      ${pipelineHTML(level)}
      ${artistBarHTML()}
    </div>`;
  }

  /* ---------------- integration ---------------- */

  function filterPill(value, label, count, active) {
    return `<button type="button" class="filter-pill ${active === value ? 'is-on' : ''}" data-act="agent-filter" data-value="${value}" aria-pressed="${active === value}">${label}<span class="pill-count">${count}</span></button>`;
  }

  function agentInstalledRow(a) {
    const on = isAgentEnabled(a);
    return `<article class="agent-row" data-agent-row="${a.id}">
      <div class="agent-main">
        ${agentBadgeHTML(a)}
        <span class="agent-title"><span class="agent-name">${a.name}</span><span class="agent-version">${a.version}</span></span>
      </div>
      <div class="path-cell">
        <code title="${esc(a.path)}">${esc(a.path)}</code>
        <span class="path-actions">
          <button type="button" class="mini-act" data-act="copy" data-copy="${esc(a.path)}" aria-label="复制技能路径">${icon('copy')}</button>
          <button type="button" class="mini-act" data-act="reveal" data-agent="${a.id}" aria-label="在 Finder 中显示">${icon('ext')}</button>
        </span>
      </div>
      <div class="agent-status">${on ? '<span class="dot"></span>已就绪' : '<span class="dot off"></span>未启用'}</div>
      <button type="button" class="switch" role="switch" aria-checked="${on}" aria-label="${a.name} 集成" data-act="toggle-agent" data-agent="${a.id}"></button>
    </article>`;
  }

  function agentMissingRow(a) {
    return `<article class="agent-row is-missing">
      <div class="agent-main">
        ${agentBadgeHTML(a, 'agent-20')}
        <span class="agent-title"><span class="agent-name">${a.name}</span><span class="agent-version">${a.source || '未安装'}</span></span>
      </div>
      <div class="missing-path">未安装 · 不提供技能链接</div>
      <button type="button" class="install-link" data-act="install-doc" data-agent="${a.id}">安装文档 ${icon('ext')}</button>
    </article>`;
  }

  function renderAgentList() {
    const q = state.agentQuery.trim().toLowerCase();
    const catalog = agentsCatalog();
    const match = (a) => !q || a.name.toLowerCase().includes(q);
    const installed = catalog.filter((a) => a.installed && match(a));
    const missing = catalog.filter((a) => !a.installed && match(a));
    const filter = state.agentFilter;
    const groups = [];
    if (filter === 'all' || filter === 'installed' || filter === 'enabled') {
      let rows = installed;
      if (filter === 'enabled') rows = rows.filter(isAgentEnabled);
      if (rows.length) {
        groups.push(`<section class="agent-group">
          <div class="group-head"><span>${filter === 'enabled' ? '已启用' : '已安装'}</span><span class="group-count">${rows.length}</span></div>
          <div class="agent-rows">${rows.map(agentInstalledRow).join('')}</div>
        </section>`);
      }
    }
    if ((filter === 'all' || filter === 'uninstalled') && missing.length) {
      const open = filter === 'uninstalled' ? true : state.uninstalledOpen;
      groups.push(`<section class="agent-group is-missing-group">
        <div class="group-head"><span>未安装</span><span class="group-count">${missing.length}</span>
          ${filter === 'uninstalled' ? '' : `<button type="button" class="group-toggle" data-act="toggle-uninstalled" aria-expanded="${open}">${open ? '收起' : '展开'} ${icon('chev', open ? 'chev up' : 'chev')}</button>`}
        </div>
        ${open ? `<div class="agent-rows">${missing.map(agentMissingRow).join('')}</div>` : ''}
      </section>`);
    }
    if (!groups.length) {
      return `<div class="agents-empty">${icon('search')}<span>没有匹配的 Agent</span>
        ${(state.agentFilter !== 'all' || q) ? '<button type="button" class="link-btn" data-act="agent-reset">清除筛选</button>' : ''}</div>`;
    }
    return groups.join('');
  }

  function renderAgents() {
    const catalog = agentsCatalog();
    const installed = installedAgents();
    const enabled = enabledAgents();
    const counts = { all: catalog.length, installed, enabled, uninstalled: catalog.length - installed };
    return `<div class="agents-view">
      <div class="agents-toolbar">
        <div class="filter-pills" role="group" aria-label="筛选 Agent">
          ${filterPill('all', '全部', counts.all, state.agentFilter)}
          ${filterPill('installed', '已安装', counts.installed, state.agentFilter)}
          ${filterPill('enabled', '已启用', counts.enabled, state.agentFilter)}
          ${filterPill('uninstalled', '未安装', counts.uninstalled, state.agentFilter)}
        </div>
        <span class="spacer"></span>
        <label class="agent-search" aria-label="筛选 Agent">
          ${icon('search')}
          <input type="text" id="agent-search" data-agent-search value="${esc(state.agentQuery)}" placeholder="筛选 Agent…" autocomplete="off" spellcheck="false">
          <button type="button" class="search-clear" data-act="agent-search-clear" aria-label="清除搜索" ${state.agentQuery ? '' : 'hidden'}>${icon('x')}</button>
          <kbd class="search-kbd">⌘F</kbd>
        </label>
        <span class="agents-time">${state.checking ? '检测中…' : checkTime()}</span>
        <button type="button" class="icon-btn ${state.checking ? 'is-spinning' : ''}" data-act="recheck" aria-label="重新检测" title="重新检测">${icon('refresh')}</button>
      </div>
      <div id="agent-list" aria-live="polite">${renderAgentList()}</div>
    </div>`;
  }

  /* ---------------- about ---------------- */

  function aboutStat(label, value) {
    return `<div class="stat"><span class="stat-label">${label}</span><span class="stat-value">${value}</span></div>`;
  }

  function aboutPath(label, path) {
    return `<div class="path-row">
      <span class="path-label">${label}</span>
      <span class="path-value" title="${esc(path)}">${esc(path)}</span>
      <span class="path-actions">
        <button type="button" class="icon-btn" data-act="copy" data-copy="${esc(path)}" aria-label="复制${label}路径">${icon('copy')}</button>
        <button type="button" class="icon-btn" data-act="reveal" data-path="${esc(path)}" aria-label="在访达中显示${label}">${icon('reveal')}</button>
      </span>
    </div>`;
  }

  function renderAbout() {
    return `<div class="about-view">
      <div class="about-hero">
        <span class="app-icon" aria-hidden="true">${octoGlyph('app-octo')}</span>
        <div class="about-name-row"><span class="about-name">Weeco</span><span class="version-chip">v1.0.0</span></div>
      </div>
      <div class="about-panel">
        <div class="about-stats">
          ${aboutStat('weeco CLI', '0.12.2')}
          ${aboutStat('技能源', '0.12.2')}
          ${aboutStat('Herdr', '0.14.2')}
        </div>
        <div class="about-divider"></div>
        <div class="paths">
          ${aboutPath('配置文件', '~/.weeco/config.json')}
          ${aboutPath('技能源', '~/.weeco/skills/weeco')}
          ${aboutPath('可执行文件', '~/.weeco/bin/weeco')}
        </div>
        <div class="about-divider"></div>
        <div class="about-actions">
          <span class="hint">未配置更新源</span>
          <span class="spacer"></span>
          <button type="button" class="small-btn" disabled>检查更新</button>
          <button type="button" class="small-btn primary-quiet" data-act="copy-diag">复制诊断信息</button>
        </div>
      </div>
    </div>`;
  }

  function renderContent() {
    if (state.page === 'overview') return renderOverview();
    if (state.page === 'members') return renderMembers();
    if (state.page === 'agents') return renderAgents();
    return renderAbout();
  }

  function toolbarMetaHTML() {
    if (state.page === 'overview') {
      const blocked = state.scenario.overview === 'blocked';
      return blocked
        ? `<span class="meta-dot bad"></span><span class="truncate">1 项需要处理</span>`
        : `<span class="meta-dot"></span><span class="truncate">一切正常</span>`;
    }
    if (state.page === 'members') {
      const problems = totalProblems();
      const saved = Date.now() - state.savedAt < 1600;
      if (problems) {
        return `<span class="issue-pill"><span class="dot"></span>${problems} 处问题未落盘</span>
          <span class="muted"><kbd>⌘Z</kbd> 撤销</span>`;
      }
      return `<span class="meta-dot"></span>
        <span class="truncate">${saved ? '已保存' : '即时生效'}</span>
        <span class="muted"><kbd>⌘Z</kbd> 撤销</span>`;
    }
    if (state.page === 'agents') {
      return `<span class="meta-dot"></span><span class="truncate">${installedAgents()} / ${agentsCatalog().length} 已安装 · ${enabledAgents()} 已启用</span>`;
    }
    return `<span class="truncate">v1.0.0</span>`;
  }

  function renderToolbarMeta() {
    $('#toolbar-meta').innerHTML = toolbarMetaHTML();
  }

  function render() {
    const root = document.documentElement;
    const sc = $('#scroller');
    const keepScroll = sc ? sc.scrollTop : 0;
    root.dataset.theme = state.theme;
    root.dataset.size = state.size;
    root.dataset.page = state.page;
    $('#page-title').textContent = PAGE_LABEL[state.page];
    $$('.nav-item').forEach((b) => {
      if (b.dataset.page === state.page) b.setAttribute('aria-current', 'page');
      else b.removeAttribute('aria-current');
    });
    const prevPipeline = state.page === 'members' ? $('.pipeline-card') : null;
    const prevPipelineH = prevPipeline ? prevPipeline.getBoundingClientRect().height : 0;
    $('#content').innerHTML = renderContent();
    if (state.page === 'members' && state.levelSwitching && prevPipelineH) {
      const card = $('.pipeline-card');
      if (card) {
        const nextH = card.getBoundingClientRect().height;
        if (Math.abs(nextH - prevPipelineH) > 0.5) {
          card.style.height = `${prevPipelineH}px`;
          card.style.overflow = 'hidden';
          card.style.transition = 'none';
          void card.offsetHeight;
          requestAnimationFrame(() => {
            card.style.transition = 'height 0.16s ease-out';
            card.style.height = `${nextH}px`;
          });
          setTimeout(() => {
            if (!card.isConnected) return;
            card.style.height = '';
            card.style.transition = '';
            card.style.overflow = '';
          }, 210);
        }
      }
    }
    renderToolbarMeta();
    renderDebugMode();
    sc.scrollTop = keepScroll;
    $('#main').classList.toggle('is-scrolled', sc.scrollTop > 0);
    closePop();
  }

  const scrollPositions = {};

  function goPage(page) {
    if (page === state.page) return;
    scrollPositions[state.page] = $('#scroller').scrollTop;
    state.page = page;
    state.copied = null;
    closePop();
    render();
    $('#scroller').scrollTop = scrollPositions[page] || 0;
    $('#main').classList.toggle('is-scrolled', $('#scroller').scrollTop > 0);
  }

  function renderDebugMode() {
    let status = '';
    if (state.page === 'overview') status = state.scenario.overview === 'blocked' ? 'Herdr 阻塞故障' : '一切正常';
    else if (state.page === 'members') status = totalProblems() ? `${totalProblems()} 处校验冲突` : '默认配置';
    else if (state.page === 'agents') status = `${installedAgents()} / ${agentsCatalog().length} 已安装 · ${enabledAgents()} 启用`;
    else status = 'v1.0.0';
    $('#db-mode').textContent = `${THEME_LABEL[state.theme]} · ${SIZE_LABEL[state.size]} · ${PAGE_LABEL[state.page]} · ${status}`;
  }

  /* ---------------- popover ---------------- */

  let popState = null;

  function closePop() {
    if (!popState) return;
    popState.el.remove();
    popState = null;
  }

  function openPop(anchor, html, opts = {}) {
    closePop();
    const el = document.createElement('div');
    el.className = 'pop' + (opts.cls ? ' ' + opts.cls : '');
    el.setAttribute('role', opts.role || 'menu');
    el.innerHTML = html;
    if (opts.width) el.style.width = opts.width + 'px';
    el.style.visibility = 'hidden';
    document.getElementById('popover-root').appendChild(el);

    const win = document.getElementById('window').getBoundingClientRect();
    const ar = anchor.getBoundingClientRect();
    const w = el.offsetWidth;
    const h = el.offsetHeight;
    let left = opts.align === 'end' ? ar.right - w : ar.left;
    let top = ar.bottom + 5;
    if (top + h > win.bottom - 8) top = ar.top - h - 5;
    top = Math.max(win.top + 8, Math.min(top, win.bottom - h - 8));
    left = Math.max(win.left + 8, Math.min(left, win.right - w - 8));
    el.style.left = Math.max(8, left) + 'px';
    el.style.top = Math.max(8, top) + 'px';
    el.style.visibility = '';

    popState = { el, anchor, onPick: opts.onPick || null, meta: opts.meta || null };
    el.addEventListener('mousedown', (e) => {
      if (e.target.closest('[data-pop-value]')) e.preventDefault();
    });
    el.addEventListener('click', (e) => {
      const item = e.target.closest('[data-pop-value]');
      if (!item || item.disabled) return;
      const value = item.dataset.popValue;
      const pick = popState && popState.onPick;
      closePop();
      if (pick) pick(value);
    });
    if (opts.focusFirst) {
      const first = el.querySelector('.pop-item:not(:disabled)');
      if (first) first.focus();
    }
    return el;
  }

  function metaOf(el) {
    return {
      scope: el.dataset.scope || 'level',
      level: el.dataset.level || '',
      index: Number(el.dataset.index || 0),
    };
  }

  function targetOf(meta) {
    if (meta.scope === 'artist') return state.artist;
    return (state.levels[meta.level] || [])[meta.index] || null;
  }

  function currentAgent(meta) {
    const t = targetOf(meta);
    return t ? t.agent : 'claude';
  }

  function openAgentMenu(anchor, meta) {
    const current = currentAgent(meta);
    const html = `<div class="pop-head">选择 Agent</div>` + AGENT_ORDER.map((a) => `
      <button type="button" class="pop-item ${current === a ? 'is-selected' : ''}" data-pop-value="${a}">
        ${badge(a)}<span class="pop-label">${AGENT_LABEL[a]}</span>${icon('check', 'pop-check')}
      </button>`).join('');
    openPop(anchor, html, {
      meta,
      width: 172,
      onPick: (agent) => pickAgent(meta, agent),
    });
  }

  function pickAgent(meta, agent) {
    const t = targetOf(meta);
    if (!t || t.agent === agent) return;
    pushHistory();
    t.agent = agent;
    if (!(AGENT_MODELS[agent] || []).includes(t.model)) t.model = '默认';
    const efforts = AGENT_EFFORTS[agent] || ['中'];
    if (!efforts.includes(t.effort)) t.effort = efforts.includes('中') ? '中' : efforts[0];
    render();
    flashSaved();
  }

  function openEffortMenu(anchor, meta) {
    const agent = currentAgent(meta);
    const efforts = AGENT_EFFORTS[agent] || [];
    const t = targetOf(meta);
    if (!t) return;
    const html = `<div class="pop-head">思考强度 · ${AGENT_LABEL[agent]} · ${efforts.length} 档</div>` +
      efforts.map((v) => `
        <button type="button" class="pop-item ${t.effort === v ? 'is-selected' : ''}" data-pop-value="${v}">
          <span class="pop-label">${v === '无' ? '无（不传强度）' : v}</span>${icon('check', 'pop-check')}
        </button>`).join('');
    openPop(anchor, html, {
      meta,
      width: 176,
      align: 'end',
      onPick: (value) => {
        const target = targetOf(meta);
        if (!target || target.effort === value) return;
        pushHistory();
        target.effort = value;
        render();
        flashSaved();
      },
    });
  }

  function moveCandidate(levelId, index, delta) {
    const list = state.levels[levelId];
    const to = index + delta;
    if (!list || to < 0 || to >= list.length) return;
    pushHistory();
    const [item] = list.splice(index, 1);
    list.splice(to, 0, item);
    render();
    flashSaved();
  }

  function deleteCandidate(levelId, index) {
    const list = state.levels[levelId];
    if (!list || list.length <= 1) return;
    pushHistory();
    list.splice(index, 1);
    render();
    flashSaved();
  }

  function addCandidate(levelId) {
    const list = state.levels[levelId];
    if (!list) return;
    pushHistory();
    const base = list[0];
    list.push({
      agent: base ? base.agent : 'claude',
      model: '默认',
      effort: base ? base.effort : '中',
    });
    render();
    flashSaved();
  }

  function modelListHTML(meta, filter, typed) {
    const agent = currentAgent(meta);
    const models = AGENT_MODELS[agent] || ['默认'];
    const q = typed ? String(filter || '').trim().toLowerCase() : '';
    let values = q
      ? models.filter((m) => m === '默认' || m.toLowerCase().includes(q))
      : models.slice();
    const current = targetOf(meta);
    const currentModel = current ? current.model : '';
    if (typed && q) {
      const exact = models.some((m) => m.toLowerCase() === q);
      const prefix = models.some((m) => m.toLowerCase().startsWith(q));
      if (!exact && !prefix) values.unshift(q);
    }
    const rows = values.map((m) => {
      const selected = currentModel === m;
      const isCustom = typed && q && m === q && !models.some((x) => x.toLowerCase() === q);
      return `<button type="button" class="pop-item ${selected ? 'is-selected' : ''}" data-pop-value="${esc(m)}" role="option" aria-selected="${selected}">
        <span class="pop-badge" aria-hidden="true">${isCustom ? SIMPLE_BADGES.custom : modelBadge(m)}</span>
        <span class="pop-label mono">${esc(m)}</span>
        <span class="pop-hint">${isCustom ? '自定义' : (m === '默认' ? 'CLI 默认' : '')}</span>
        ${icon('check', 'pop-check')}
      </button>`;
    }).join('');
    return `<div class="pop-head">模型 · ${AGENT_LABEL[agent]}</div>${rows || '<div class="combo-empty">没有匹配的模型，回车使用输入值</div>'}`;
  }

  function openModelMenu(anchor, meta, input, typed) {
    openPop(anchor.closest('.c-model'), modelListHTML(meta, input ? input.value : '', typed), {
      cls: 'combo-pop',
      role: 'listbox',
      width: Math.max(236, Math.min(316, anchor.closest('.c-model').offsetWidth + 20)),
      align: 'start',
      meta: { ...meta, input },
      onPick: (value) => commitModel(meta, value),
    });
  }

  function commitModel(meta, value) {
    const target = targetOf(meta);
    if (!target) return;
    const next = String(value || '').trim() || '默认';
    const changed = target.model !== next;
    if (changed) {
      pushHistory();
      target.model = next;
      flashSaved();
    }
    // Always re-render: a pick equal to the stored value must still discard
    // whatever was typed into the input.
    render();
  }

  /* ---------------- mutations from the page ---------------- */

  function selectLevel(id) {
    if (!levelById(id) || state.selectedLevel === id) return;
    state.selectedLevel = id;
    state.levelSwitching = true;
    render();
    setTimeout(() => { state.levelSwitching = false; }, 170);
  }

  function refreshAgentList() {
    const list = $('#agent-list');
    if (list) list.innerHTML = renderAgentList();
  }

  function setAgentFilter(value) {
    if (!['all', 'installed', 'enabled', 'uninstalled'].includes(value)) return;
    state.agentFilter = value;
    render();
  }

  function clearAgentSearch(focus) {
    state.agentQuery = '';
    const input = $('#agent-search');
    if (input) {
      input.value = '';
      const clear = input.closest('.agent-search').querySelector('.search-clear');
      if (clear) clear.hidden = true;
      if (focus) input.focus();
    }
    refreshAgentList();
  }

  function toggleComic() {
    state.comicOpen = !state.comicOpen;
    savePrefs();
    const section = $('.quickstart');
    if (!section) return;
    section.dataset.open = String(state.comicOpen);
    const openInner = $('.qs-open-inner');
    const shutInner = $('.qs-shut-inner');
    if (openInner) openInner.inert = !state.comicOpen;
    if (shutInner) shutInner.inert = state.comicOpen;
    $$('[data-act="comic-toggle"]').forEach((b) => b.setAttribute('aria-expanded', String(state.comicOpen)));
  }

  function recheck() {
    if (state.checking) return;
    state.checking = true;
    $$('[data-act="recheck"]').forEach((b) => {
      b.disabled = true;
      b.classList.add('is-spinning');
      if (b.classList.contains('small-btn') || b.classList.contains('link-btn')) {
        b.innerHTML = icon('refresh') + '检测中…';
      }
    });
    toast('正在重新检测…');
    setTimeout(() => {
      state.checking = false;
      state.lastCheck = '12 月 9 日 20:44';
      render();
      toast('重新检测完成');
    }, 780);
  }

  function undo() {
    if (!state.history.length) {
      toast('没有可撤销的改动');
      return;
    }
    const prev = state.history.pop();
    state.levels = prev.levels;
    state.artist = prev.artist;
    if (state.page !== 'members') {
      state.page = 'members';
    }
    render();
    flashSaved();
    toast('已撤销上一个改动');
  }

  function flashButton(button, replacement) {
    const original = button.innerHTML;
    button.innerHTML = replacement;
    button.classList.add('flash');
    clearTimeout(button._flash);
    button._flash = setTimeout(() => {
      button.innerHTML = original;
      button.classList.remove('flash');
    }, 1300);
  }

  function handleAction(act, button) {
    switch (act) {
      case 'select-level': selectLevel(button.dataset.level); break;
      case 'agent-filter': setAgentFilter(button.dataset.value); break;
      case 'toggle-uninstalled': state.uninstalledOpen = !state.uninstalledOpen; refreshAgentList(); break;
      case 'agent-search-clear': clearAgentSearch(true); break;
      case 'agent-reset': state.agentFilter = 'all'; state.agentQuery = ''; render(); break;
      case 'comic-toggle': toggleComic(); break;
      case 'recheck': recheck(); break;
      case 'copy': copyText(button.dataset.copy || ''); flashButton(button, icon('check')); break;
      case 'goto-agents': goPage('agents'); break;
      case 'copy-weeco':
        copyText('/weeco ', '已复制 /weeco');
        state.copied = 'weeco';
        render();
        setTimeout(() => {
          if (state.copied === 'weeco') { state.copied = null; if (state.page === 'overview') render(); }
        }, 1800);
        break;
      case 'agent-menu': openAgentMenu(button, metaOf(button)); break;
      case 'effort-menu': openEffortMenu(button, metaOf(button)); break;
      case 'model-menu': {
        const meta = metaOf(button);
        const input = button.closest('.c-model').querySelector('input');
        if (input) openModelMenu(button, meta, input, false);
        break;
      }
      case 'effort-pick': {
        const meta = metaOf(button);
        const target = targetOf(meta);
        if (target && target.effort !== button.dataset.value) {
          pushHistory();
          target.effort = button.dataset.value;
          flashSaved();
          render();
        }
        break;
      }
      case 'cand-up': moveCandidate(button.dataset.level, Number(button.dataset.index), -1); break;
      case 'cand-down': moveCandidate(button.dataset.level, Number(button.dataset.index), 1); break;
      case 'cand-delete': deleteCandidate(button.dataset.level, Number(button.dataset.index)); break;
      case 'model-clear': commitModel(metaOf(button), '默认'); break;
      case 'add-cand': addCandidate(button.dataset.level); break;
      case 'toggle-agent': {
        const id = button.dataset.agent;
        if (button.classList.contains('busy')) return;
        const next = button.getAttribute('aria-checked') !== 'true';
        button.classList.add('busy');
        const row = button.closest('.agent-row');
        const status = row && row.querySelector('.agent-status');
        if (status) status.innerHTML = '<span class="dot off"></span>切换中…';
        setTimeout(() => {
          state.switches[id] = next;
          render();
          toast(`${AGENT_LABEL[id]} ${next ? '已启用' : '已停用'}`);
        }, 520);
        break;
      }
      case 'install-doc': toast('原型：正式版会打开 Herdr 安装文档'); break;
      case 'reveal': toast('原型：正式版会在访达中显示该路径'); break;
      case 'copy-diag':
        copyText('Weeco 1.0.0 · weeco v0.12.2 · Herdr v0.14.2 · macOS 15.2 · 配置与技能源已就绪');
        flashButton(button, `${icon('check')}已复制`);
        break;
      default: break;
    }
  }

  /* ---------------- model input ---------------- */

  function commitFromInput(input) {
    const meta = metaOf(input);
    commitModel(meta, input.value);
  }

  function initModelInput() {
    const root = $('#window');

    root.addEventListener('focusin', (e) => {
      const input = e.target.closest && e.target.closest('[data-model-input]');
      if (!input) return;
      if (popState && popState.meta && popState.meta.input === input) return;
      openModelMenu(input, metaOf(input), input, false);
    });

    root.addEventListener('input', (e) => {
      const input = e.target.closest && e.target.closest('[data-model-input]');
      if (!input) return;
      const clear = input.closest('.c-model').querySelector('.c-clear');
      if (clear) clear.hidden = !input.value.trim() || input.value.trim() === '默认';
      if (popState && popState.meta && popState.meta.input === input) {
        popState.el.innerHTML = modelListHTML(popState.meta, input.value, true);
      }
    });

    root.addEventListener('keydown', (e) => {
      const input = e.target.closest && e.target.closest('[data-model-input]');
      if (!input) return;
      if (e.key === 'Enter') {
        e.preventDefault();
        closePop();
        commitFromInput(input);
        input.blur();
      } else if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        closePop();
        const target = targetOf(metaOf(input));
        if (target) input.value = target.model;
        input.blur();
      } else if (e.key === 'ArrowDown') {
        const first = popState && popState.el.querySelector('.pop-item:not(:disabled)');
        if (first) { e.preventDefault(); first.focus(); }
      }
    });

    root.addEventListener('focusout', (e) => {
      const input = e.target.closest && e.target.closest('[data-model-input]');
      if (!input) return;
      const box = input.closest('.c-model');
      if (e.relatedTarget && box && box.contains(e.relatedTarget)) return;
      setTimeout(() => {
        if (!input.isConnected) return;
        if (document.activeElement === input) return;
        if (popState && popState.meta && popState.meta.input === input) return;
        commitFromInput(input);
      }, 0);
    });
  }

  /* ---------------- drag to reorder ---------------- */

  function initDrag() {
    const root = $('#window');
    let drag = null;

    root.addEventListener('dragstart', (e) => {
      const item = e.target.closest('.cand-item');
      if (!item || item.getAttribute('draggable') !== 'true') return;
      if (e.target.closest('input, button')) return;
      drag = { level: item.dataset.dragLevel, index: Number(item.dataset.dragIndex) };
      item.classList.add('is-dragging');
      e.dataTransfer.effectAllowed = 'move';
      e.dataTransfer.setData('text/plain', 'candidate');
    });

    root.addEventListener('dragover', (e) => {
      if (!drag) return;
      const item = e.target.closest('.cand-item');
      if (!item || item.dataset.dragLevel !== drag.level) return;
      e.preventDefault();
      e.dataTransfer.dropEffect = 'move';
      $$('.cand-item.is-drop', root).forEach((c) => c.classList.remove('is-drop'));
      item.classList.add('is-drop');
    });

    root.addEventListener('dragleave', (e) => {
      const item = e.target.closest('.cand-item');
      if (item) item.classList.remove('is-drop');
    });

    root.addEventListener('drop', (e) => {
      const item = e.target.closest('.cand-item');
      if (!drag || !item || item.dataset.dragLevel !== drag.level) return;
      e.preventDefault();
      const to = Number(item.dataset.dragIndex);
      const from = drag.index;
      $$('.cand-item.is-drop', root).forEach((c) => c.classList.remove('is-drop'));
      if (from !== to) {
        const list = state.levels[drag.level];
        pushHistory();
        const [moved] = list.splice(from, 1);
        list.splice(to, 0, moved);
        render();
        flashSaved();
      }
      drag = null;
    });

    root.addEventListener('dragend', () => {
      drag = null;
      $$('.cand-item.is-dragging', root).forEach((c) => c.classList.remove('is-dragging'));
    });
  }

  /* ---------------- debug bar ---------------- */

  function setSeg(seg, value) {
    $$(`.db-seg[data-seg="${seg}"] button`).forEach((b) => {
      b.classList.toggle('is-on', b.dataset.value === value);
    });
  }

  function applyScenario(which, value) {
    if (which === 'overview') {
      state.scenario.overview = value;
      setSeg('overview', value);
      if (state.page === 'overview') render();
    } else {
      state.scenario.members = value;
      state.history = [];
      state.levels = value === 'conflict' ? conflictLevels() : defaultLevels();
      state.artist = defaultArtist();
      state.selectedLevel = value === 'conflict' ? 'senior' : 'mid';
      state.levelSwitching = false;
      state.savedAt = 0;
      setSeg('members', value);
      if (state.page === 'members') render();
    }
    renderDebugMode();
  }

  function resetAll() {
    state.theme = 'light';
    state.size = 'md';
    state.page = 'overview';
    state.scenario = { overview: 'ok', members: 'default' };
    state.levels = defaultLevels();
    state.artist = defaultArtist();
    state.selectedLevel = 'mid';
    state.levelSwitching = false;
    state.agentsMode = 4;
    state.agentFilter = 'all';
    state.agentQuery = '';
    state.uninstalledOpen = true;
    state.comicOpen = true;
    state.switches = {
      claude: true, codex: true, pi: true, cursor: true, windsurf: false,
      cline: true, aider: true, goose: true, amp: true, roo: false, opencode: false,
    };
    state.history = [];
    state.savedAt = 0;
    state.copied = null;
    state.lastCheck = '12 月 9 日 20:41';
    state.checking = false;
    savePrefs();
    setSeg('theme', 'light');
    setSeg('size', 'md');
    setSeg('overview', 'ok');
    setSeg('members', 'default');
    setSeg('agents', '4');
    render();
    toast('原型已重置');
  }

  function initDebugBar() {
    $('.debugbar').addEventListener('click', (e) => {
      const segButton = e.target.closest('.db-seg button');
      if (segButton) {
        const seg = segButton.closest('.db-seg').dataset.seg;
        const value = segButton.dataset.value;
        if (seg === 'theme') {
          state.theme = value;
          document.documentElement.dataset.theme = value;
          setSeg('theme', value);
          renderDebugMode();
        } else if (seg === 'size') {
          state.size = value;
          document.documentElement.dataset.size = value;
          setSeg('size', value);
          closePop();
          renderDebugMode();
        } else if (seg === 'overview' || seg === 'members') {
          applyScenario(seg, value);
        } else if (seg === 'agents') {
          state.agentsMode = Number(value) === 12 ? 12 : 4;
          setSeg('agents', String(state.agentsMode));
          render();
          renderDebugMode();
        }
        return;
      }
      if (e.target.closest('#db-reset')) resetAll();
    });
  }

  /* ---------------- init ---------------- */

  function init() {
    $$('.nav-item').forEach((button) => {
      button.addEventListener('click', () => goPage(button.dataset.page));
    });

    $('#window').addEventListener('click', (e) => {
      const button = e.target.closest('[data-act]');
      if (!button) return;
      handleAction(button.dataset.act, button);
    });

    $('#window').addEventListener('input', (e) => {
      const input = e.target.closest && e.target.closest('[data-agent-search]');
      if (!input) return;
      state.agentQuery = input.value;
      const clear = input.closest('.agent-search').querySelector('.search-clear');
      if (clear) clear.hidden = !input.value;
      refreshAgentList();
    });

    const scroller = $('#scroller');
    scroller.addEventListener('scroll', () => {
      $('#main').classList.toggle('is-scrolled', scroller.scrollTop > 0);
    });

    document.addEventListener('mousedown', (e) => {
      if (!popState) return;
      if (popState.el.contains(e.target)) return;
      if (popState.anchor && popState.anchor.contains(e.target)) return;
      closePop();
    }, true);

    window.addEventListener('scroll', (e) => {
      if (popState && !popState.el.contains(e.target)) closePop();
    }, true);

    window.addEventListener('resize', closePop);

    document.addEventListener('keydown', (e) => {
      const typing = document.activeElement && /^(INPUT|TEXTAREA)$/.test(document.activeElement.tagName);

      if (popState) {
        if (e.key === 'Escape') {
          e.preventDefault();
          const meta = popState.meta;
          closePop();
          if (meta && meta.input) meta.input.focus();
          return;
        }
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
          const items = $$('.pop-item:not(:disabled)', popState.el);
          if (!items.length) return;
          e.preventDefault();
          const current = items.indexOf(document.activeElement);
          const next = e.key === 'ArrowDown'
            ? items[Math.min(items.length - 1, current + 1)]
            : items[Math.max(0, current - 1)];
          next.focus();
          return;
        }
      }

      if ((e.metaKey || e.ctrlKey) && !e.altKey) {
        if (e.key.toLowerCase() === 'f' && state.page === 'agents') {
          e.preventDefault();
          const search = $('#agent-search');
          if (search) { search.focus(); search.select(); }
          return;
        }
        if (e.key.toLowerCase() === 'z' && !e.shiftKey) {
          if (typing) return;
          e.preventDefault();
          undo();
          return;
        }
        if (['1', '2', '3', '4'].includes(e.key)) {
          e.preventDefault();
          goPage(['overview', 'members', 'agents', 'about'][Number(e.key) - 1]);
        }
      }
    });

    initModelInput();
    initDrag();
    initDebugBar();
    render();
  }

  init();
})();
