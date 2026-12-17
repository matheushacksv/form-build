import { describe, expect, it } from 'vitest';
import { suggestEmail } from './email-typo.ts';

describe('suggestEmail', () => {
	it.each([
		['joao@gmial.com', 'joao@gmail.com'],
		['joao@gmail.con', 'joao@gmail.com'],
		['joao@gmail.co', 'joao@gmail.com'],
		['joao@gmai.com', 'joao@gmail.com'],
		['Joao@Hotmal.com', 'joao@hotmail.com'],
		['maria@hotmail.com.bt', 'maria@hotmail.com.br'],
		['maria@outlok.com', 'maria@outlook.com'],
		['maria@yaho.com.br', 'maria@yahoo.com.br'],
		['maria@gmail.com.br', 'maria@gmail.com'],
		['ana@icloud.co', 'ana@icloud.com'],
		['ana@empresa.con', 'ana@empresa.com'],
		['ana@empresa.com.vr', 'ana@empresa.com.br']
	])('%s -> %s', (typed, fixed) => {
		expect(suggestEmail(typed)).toBe(fixed);
	});

	it.each([
		'joao@gmail.com',
		'joao@hotmail.com.br',
		'joao@uol.com.br',
		'joao@empresa.com.br',
		'joao@grupoenriquecedor.com.br',
		'joao@ig.com.br',
		'joao@terra.com.br',
		'joao@',
		'joao',
		'@gmail.com',
		''
	])('leaves %s alone', (typed) => {
		expect(suggestEmail(typed)).toBe('');
	});
});
