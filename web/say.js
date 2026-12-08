// Words said the same way on the computer's pages and on the phone's: a place, a pay range, how many
// applied, what a person is to you. Nothing here reads or keeps anything; the phone's door hands out
// this one file of the computer's code (internal/api/reach.go) so the two never say a thing differently.

// LinkedIn's bounds are kept one off the number: "Be among the first 25" is 24
// ("under 25"), "Over 100" is 101 ("100+"). 200 is "Over 200" from before.
export const applicantsText = n => (n === 24 ? 'under 25' : n === 200 || (n > 100 && n % 100 === 1) ? `${n - n % 100}+` : String(n));

// A place as a person would say it: "Toronto, Ontario, Canada" is "Toronto, ON", "Old Town, City of Toronto" is
// "Old Town, Toronto". Sources each write places their own way; the full words stay in the tooltip.
const REGION = { ontario: 'ON', quebec: 'QC', 'québec': 'QC', 'british columbia': 'BC', alberta: 'AB', manitoba: 'MB', saskatchewan: 'SK', 'nova scotia': 'NS', 'new brunswick': 'NB', 'newfoundland and labrador': 'NL', 'prince edward island': 'PE', yukon: 'YT', 'northwest territories': 'NT', nunavut: 'NU' };
const COUNTRY = /^(canada|ca|can|united states|united states of america|usa|us|united kingdom|uk)$/i;
export const tidyPlace = s => {
  const raw = String(s || '').trim();
  if (/[;/|]/.test(raw)) return raw;                    // several places in one line: left as written
  const note = (raw.match(/\s*\([^)]*\)\s*$/) || [''])[0];   // "(Hybrid)" at the end stays
  let parts = raw.slice(0, raw.length - note.length).split(',').map(x => x.trim().replace(/^City of /i, '')).filter(Boolean);
  const region = x => REGION[x.toLowerCase()] || (/^[A-Z]{2}$/.test(x) ? x : '');
  // town, region, country: the country goes, and only when the part before it is a region we know
  if (parts.length >= 3 && COUNTRY.test(parts[parts.length - 1]) && region(parts[parts.length - 2])) parts = parts.slice(0, -1);
  parts = parts.map((x, i) => (i && REGION[x.toLowerCase()]) || x).filter((x, i, a) => !i || x.toLowerCase() !== a[i - 1].toLowerCase());
  return parts.length ? parts.join(', ') + note.replace(/^\s*/, ' ').trimEnd() : '';
};

// "$110,000–$150,000 a year" said short, so it fits a column: "$110k–$150k".
export function shortPay(p) {
  if (!p) return '';
  // Whole-dollar cents say nothing: "$85,500.00" is "$85.5k", "$85.00/hr" is "$85/h".
  // "CAD 85500–185000" is "C$85.5k–185k": plain figures of five digits and up are yearly.
  return String(p).replace(/\bCA\$/g, 'C$$').replace(/\s*[—-]\s*(?=[A-Z$€£]*\s*\d)/g, '–').replace(/\bCAD\s*\$?\s*/g, 'C$$').replace(/(?<![\d.,])(\d{5,7})(?:\.00)?(?![\d,])/g, (_, n) => (+n / 1000).toFixed(1).replace(/\.0$/, '') + 'k').replace(/(\d)\.00(?!\d)/g, '$1').replace(/\b(\d{2,3})[\s\u00a0\u202f]000\s*\$/g, '$$$1k').replace(/(?<![\d.,])(\d{2,3}),(\d{3})(?:\.00)?(?![\d,])/g, (_, a, b) => (+(a + b) / 1000).toFixed(1).replace(/\.0$/, '') + 'k').replace(/(\d),(\d)00(?!\d)/g, '$1.$2k').replace(/\.0k/g, 'k').replace(/\s*(a|per|\/)\s*(year|yr|annum)\b\.?/gi, '').replace(/\s*(a|per|\/)\s*(hour|hr)\b\.?/gi, '/h').replace(/\s*(a|an|per|\/)\s*(hour|hr)\b\.?/gi, '/h').replace(/(?<=[\dkh])\s+(to|-|–|—)\s+/g, '–').replace(/^((?:[A-Z]{1,3})?[$€£])([\d.,]+k?)–\1(?=\d)/, '$1$2–').trim();
}

export const KIND = { knows_work: 'Knows your work', made_move: 'Made the same move', same_roots: 'Shares your roots', same_craft: 'Does your work', mentor: 'Mentor', recruiter: 'Recruiter', manager: 'Hiring manager', contact: 'You know them' };
