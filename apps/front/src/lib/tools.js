import {
	faBook,
	faCircleInfo,
	faClock,
	faCode,
	faDiceFive,
	faFilePdf,
	faFingerprint,
	faGlobe,
	faKey,
	faLink,
	faNetworkWired,
	faPalette,
	faParagraph,
	faRightLeft,
	faShip,
	faSitemap,
	faSpellCheck,
	faSquareRootVariable,
	faTableList
} from '@fortawesome/free-solid-svg-icons';

/**
 * @typedef {Object} Tool
 * @property {string} path Where the tool lives, on this site or elsewhere
 * @property {string} label What the menu shows, like a path in a terminal
 * @property {string} name Used in the page title
 * @property {string} description One line, on the home grid and in the meta description
 * @property {import('@fortawesome/fontawesome-common-types').IconDefinition} icon
 * @property {boolean} [external] Opens in a new tab: another site, the API docs or static files
 */

/** @type {Tool[]} */
export const tools = [
	{
		path: '/about',
		label: '/about',
		name: 'About',
		description: 'What utile.space is and how it is built',
		icon: faCircleInfo
	},
	{
		path: '/api',
		label: '/api',
		name: 'API',
		description: 'The free utile.space API and its license',
		icon: faCode
	},
	{
		path: '/base64',
		label: '/base64',
		name: 'Base64',
		description: 'Encode or decode text in Base64',
		icon: faRightLeft
	},
	{
		path: '/battleships',
		label: '/battleships',
		name: 'Battleships',
		description: 'Battleships against the computer or a friend, with sealed fleets',
		icon: faShip
	},
	{
		path: '/color',
		label: '/color',
		name: 'Color picker',
		description: 'Pick a color and check its contrast',
		icon: faPalette
	},
	{
		path: '/dice',
		label: '/d[2-100]',
		name: 'Dice',
		description: 'Roll dice from d2 to d100',
		icon: faDiceFive
	},
	{
		path: '/dns',
		label: '/dns',
		name: 'DNS resolver',
		description: 'Resolve A, AAAA, CNAME, MX, TXT and more',
		icon: faGlobe
	},
	{
		path: '/api/docs/',
		label: '/docs',
		name: 'API docs',
		description: 'The API documentation (Swagger)',
		icon: faBook,
		external: true
	},
	{
		path: '/int2english',
		label: '/int2english',
		name: 'Int2English',
		description: 'Write an integer in English words',
		icon: faSpellCheck
	},
	{
		path: 'https://ip.alvesdi.as',
		label: '/ip',
		name: 'My IP',
		description: 'Get your IP address',
		icon: faNetworkWired,
		external: true
	},
	{
		path: '/json',
		label: '/json',
		name: 'JSON tree view',
		description: 'Explore a JSON document as a tree',
		icon: faSitemap
	},
	{
		path: '/json2csv',
		label: '/json2csv',
		name: 'JSON to CSV',
		description: 'Convert a JSON array to CSV',
		icon: faTableList
	},
	{
		path: '/links',
		label: '/links',
		name: 'Links',
		description: 'Curated links for software engineers',
		icon: faLink
	},
	{
		path: '/lorem',
		label: '/lorem',
		name: 'Lorem ipsum',
		description: 'Generate lorem ipsum paragraphs',
		icon: faParagraph
	},
	{
		path: '/math',
		label: '/math',
		name: 'Math',
		description: 'π and τ, up to a million decimals',
		icon: faSquareRootVariable
	},
	{
		path: '/password',
		label: '/password',
		name: 'Password generator',
		description: 'Generate a random password, in your browser only',
		icon: faKey
	},
	{
		path: '/pdf/',
		label: '/pdf',
		name: 'Free PDFs',
		description: 'Free PDF files I am resharing',
		icon: faFilePdf,
		external: true
	},
	{
		path: '/timestamp',
		label: '/timestamp',
		name: 'Timestamp',
		description: 'Convert a Unix timestamp to a date and back',
		icon: faClock
	},
	{
		path: '/uuid',
		label: '/uuid',
		name: 'UUID generator',
		description: 'Generate UUIDs v1, v4 and v7',
		icon: faFingerprint
	}
];

/**
 * The tool shown at a pathname, if any.
 * @param {string} pathname
 */
export function toolAt(pathname) {
	const path = pathname.replace(/\/+$/, '') || '/';
	return tools.find((tool) => !tool.external && tool.path === path);
}
