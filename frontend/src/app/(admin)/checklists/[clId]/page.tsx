'use client';

import { useParams } from 'next/navigation';
import ChecklistBuilder from './ChecklistBuilder';

export default function EditChecklistPage() {
  const { clId } = useParams();
  return <ChecklistBuilder clId={clId as string} />;
}
