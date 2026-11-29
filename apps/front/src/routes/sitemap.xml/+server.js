import * as sitemap from 'super-sitemap/sveltekit';

export const GET = async () => {
	return await sitemap.response({
		origin: 'https://utile.space'
	});
};
