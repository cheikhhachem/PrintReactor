import { writable } from 'svelte/store';
import type { FileItem } from '../types';

export const queue = writable<FileItem[]>([]);
