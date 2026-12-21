// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// https://astro.build/config
export default defineConfig({
	site: 'https://vivasoft-ltd.github.io',
	base: '/trackd',
	integrations: [
		starlight({
			title: 'trackd',
			description:
				'A GPS tracking server: save location pings, read their history, and watch members move live.',
			social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/vivasoft-ltd/trackd' }],
			customCss: ['./src/styles/custom.css'],
			sidebar: [
				{ label: 'Start here', items: [{ autogenerate: { directory: 'start' } }] },
				{ label: 'Guides', items: [{ autogenerate: { directory: 'guides' } }] },
				{ label: 'API reference', items: [{ autogenerate: { directory: 'api' } }] },
				{ label: 'Reference', items: [{ autogenerate: { directory: 'reference' } }] },
			],
		}),
	],
});
