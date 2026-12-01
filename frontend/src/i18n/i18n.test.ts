import { describe, it, expect, beforeAll } from 'vitest';
import { translateText } from './translations';
import { initAutoTranslate, setLang, getLang } from './autoTranslate';

describe('translateText', () => {
  it('keeps English as is', () => expect(translateText('Log in', 'en')).toBe('Log in'));
  it('translates to Russian and Kazakh', () => {
    expect(translateText('Log in', 'ru')).toBe('Войти');
    expect(translateText('Log in', 'kk')).toBe('Кіру');
  });
  it('keeps surrounding spaces and requirement codes', () => {
    expect(translateText(' Reset Filters ', 'ru')).toBe(' Сбросить фильтры ');
    expect(translateText('Search & Filter Excursions (FR-19)', 'ru')).toBe('Поиск и фильтры экскурсий (FR-19)');
  });
  it('leaves unknown text untouched', () => expect(translateText('Aidar Guide', 'kk')).toBe('Aidar Guide'));
});

describe('DOM switcher', () => {
  beforeAll(() => {
    document.body.innerHTML = '<nav><a id="a">Excursions</a><input id="i" placeholder="Password"></nav>';
    initAutoTranslate();
  });
  it('switches RU -> KZ -> EN and restores the original text', async () => {
    setLang('ru');
    expect(document.getElementById('a')!.textContent).toBe('Экскурсии');
    expect((document.getElementById('i') as HTMLInputElement).placeholder).toBe('Пароль');
    setLang('kk');
    expect(document.getElementById('a')!.textContent).toBe('Экскурсиялар');
    setLang('en');
    expect(document.getElementById('a')!.textContent).toBe('Excursions');
    expect(getLang()).toBe('en');
  });
  it('translates content that React adds later', async () => {
    setLang('ru');
    const b = document.createElement('button');
    b.textContent = 'Register';
    document.body.appendChild(b);
    await Promise.resolve();
    await Promise.resolve();
    expect(b.textContent).toBe('Регистрация');
  });
  it('does not translate the switcher itself', () => {
    const labels = [...document.querySelectorAll('#tis-lang-switch button')].map((x) => x.textContent);
    expect(labels).toEqual(['EN', 'RU', 'KZ']);
  });
});
