if (typeof navigator !== 'undefined') {
  Object.defineProperty(navigator, 'language', {
    configurable: true,
    value: 'de-DE',
  });
  Object.defineProperty(navigator, 'languages', {
    configurable: true,
    value: ['de-DE'],
  });
}
