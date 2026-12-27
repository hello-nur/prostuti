import { type Homework, HomeworkRow } from '@/components/Homework';
import Pager from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated } from '@/types';

interface Student {
    user_id: number;
    name: string;
    week_xp: number;
    practised: number;
    mastered: number;
    done: number;
}

export default function ClassShow({
    classroom,
    homework,
    students,
}: {
    classroom: {
        id: number;
        name: string;
        invite_code: string;
        teacher?: { name: string };
    };
    homework: Paginated<Homework>;
    students: Student[];
}) {
    return (
        <AdminLayout title={classroom.name}>
            <h1 className="text-2xl font-bold">{classroom.name}</h1>
            <p className="mt-1 text-sm text-mute">
                {classroom.teacher?.name} · class code{' '}
                <b className="font-mono tracking-widest">{classroom.invite_code}</b>
            </p>
            <section data-list>
                <h2 className="mt-6 text-lg font-semibold">Homework · বাড়ির কাজ</h2>
                <ul className="card mt-2 divide-y divide-line">
                    {homework.data.map((h) => (
                        <li key={h.id}>
                            <HomeworkRow homework={h} />
                        </li>
                    ))}
                    {homework.data.length === 0 && <li className="p-6 text-center text-mute">No homework yet.</li>}
                </ul>
                <Pager page={homework} />
            </section>
            <h2 className="mt-6 text-lg font-semibold">Students · শিক্ষার্থী</h2>
            <div className="card mt-2 overflow-x-auto">
                <table className="w-full text-sm">
                    <thead className="text-left text-mute">
                        <tr>
                            <th className="p-3">Student</th>
                            <th className="p-3 text-right">Homework finished</th>
                            <th className="p-3 text-right">XP this week</th>
                            <th className="p-3 text-right">Chapters practised / mastered</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {students.map((s) => (
                            <tr key={s.user_id}>
                                <td className="p-3">{s.name}</td>
                                <td className="p-3 text-right tabular-nums">
                                    {s.done} / {homework.total}
                                </td>
                                <td className="p-3 text-right tabular-nums">{s.week_xp}</td>
                                <td className="p-3 text-right tabular-nums">
                                    {s.practised} / {s.mastered}
                                </td>
                            </tr>
                        ))}
                        {students.length === 0 && (
                            <tr>
                                <td colSpan={4} className="p-6 text-center text-mute">
                                    No students yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </AdminLayout>
    );
}
