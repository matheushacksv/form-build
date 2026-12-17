import { createContext } from 'svelte';
export type User = {
	id: string;
	name: string;
	email: string;
	role: 'admin' | 'member';
	company_id: string;
};
export const [currentUser, setCurrentUser] = createContext<() => User | null>();
export function roleName(role: User['role']) {
	return role === 'admin' ? 'Administrador' : 'Membro';
}
