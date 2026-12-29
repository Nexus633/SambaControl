import { useEffect, useMemo, useState } from 'react';
import { useLanguage } from '../i18n';

export const PAGE_SIZE_OPTIONS = [10, 25, 50] as const;

export function usePagination<T>(items: readonly T[], defaultPageSize = 10) {
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(defaultPageSize);

  const totalItems = items.length;
  const totalPages = Math.max(1, Math.ceil(totalItems / pageSize));
  const safePage = Math.min(Math.max(1, page), totalPages);

  useEffect(() => {
    if (page !== safePage) {
      setPage(safePage);
    }
  }, [page, safePage]);

  const startIndex = (safePage - 1) * pageSize;
  const endIndex = Math.min(startIndex + pageSize, totalItems);

  const pageItems = useMemo(
    () => items.slice(startIndex, endIndex),
    [items, startIndex, endIndex],
  );

  return {
    page: safePage,
    setPage,
    pageSize,
    setPageSize: (nextSize: number) => {
      setPageSize(nextSize);
      setPage(1);
    },
    totalPages,
    totalItems,
    startIndex,
    endIndex,
    pageItems,
  };
}

type Props = {
  page: number;
  pageSize: number;
  totalItems: number;
  totalPages: number;
  startIndex: number;
  endIndex: number;
  onPageChange: (page: number) => void;
  onPageSizeChange: (pageSize: number) => void;
};

export default function TablePagination({
  page,
  pageSize,
  totalItems,
  totalPages,
  startIndex,
  endIndex,
  onPageChange,
  onPageSizeChange,
}: Props) {
  const { t } = useLanguage();

  if (totalItems <= 10 && totalPages <= 1) {
    return null;
  }

  return (
    <div className="table-pagination">
      <span className="pagination-range">
        {t('app.paginationRange', {
          from: totalItems === 0 ? 0 : startIndex + 1,
          to: endIndex,
          total: totalItems,
        })}
      </span>
      <div className="pagination-controls">
        <label className="pagination-size">
          <span>{t('app.paginationPerPage')}</span>
          <select
            value={pageSize}
            onChange={(event) => onPageSizeChange(Number(event.target.value))}
          >
            {PAGE_SIZE_OPTIONS.map((size) => (
              <option key={size} value={size}>{size}</option>
            ))}
          </select>
        </label>
        <button
          className="secondary-button"
          type="button"
          disabled={page <= 1}
          onClick={() => onPageChange(page - 1)}
        >
          {t('app.paginationPrev')}
        </button>
        <span className="pagination-page">
          {t('app.paginationPageOf', { page, total: totalPages })}
        </span>
        <button
          className="secondary-button"
          type="button"
          disabled={page >= totalPages}
          onClick={() => onPageChange(page + 1)}
        >
          {t('app.paginationNext')}
        </button>
      </div>
    </div>
  );
}
