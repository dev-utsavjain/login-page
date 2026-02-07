import { useState } from 'react';
import * as Icons from 'lucide-react';

const Icon = ({ name, ...props }) => {
  const LucideIcon = Icons?.[name] || Icons.HelpCircle;
  return <LucideIcon {...props} />;
};

const LoginForm = ({ onLogin }) => {
  const [form, setForm] = useState({ email: '', password: '' });
  const [isLoading, setIsLoading] = useState(false);

  const handleChange = (e) => setForm({ ...form, [e.target.name]: e.target.value });

  const handleSubmit = async (e) => {
    e.preventDefault();
    setIsLoading(true);
    // TODO: connect /api/auth/login endpoint
    setTimeout(() => {
      onLogin(form);
      setIsLoading(false);
    }, 800);
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      <label className="flex items-center gap-3 border-2 border-black p-4">
        <input
          type="checkbox"
          checked={!!form.email}
          readOnly
          className="w-5 h-5 appearance-none border-2 border-black checked:bg-black checked:text-white"
        />
        <input
          name="email"
          type="email"
          placeholder="Email"
          value={form.email}
          onChange={handleChange}
          required
          className="flex-1 bg-transparent outline-none placeholder:text-gray-500"
        />
      </label>
      <label className="flex items-center gap-3 border-2 border-black p-4">
        <input
          type="checkbox"
          checked={!!form.password}
          readOnly
          className="w-5 h-5 appearance-none border-2 border-black checked:bg-black checked:text-white"
        />
        <input
          name="password"
          type="password"
          placeholder="Password"
          value={form.password}
          onChange={handleChange}
          required
          className="flex-1 bg-transparent outline-none placeholder:text-gray-500"
        />
      </label>
      <button
        type="submit"
        disabled={isLoading}
        className="w-full border-2 border-black bg-white text-black py-4 hover:bg-black hover:text-white active:invert transition-all duration-300"
      >
        {isLoading ? 'Authenticating…' : 'Login'}
      </button>
    </form>
  );
};

const TaskCard = ({ done, text }) => (
  <div className="flex items-center gap-3 text-lg">
    <Icon
      name={done ? 'CheckSquare' : 'Square'}
      className={`w-6 h-6 ${done ? 'text-black' : 'text-gray-400'}`}
    />
    <span className={done ? 'line-through text-gray-400' : 'text-black'}>{text}</span>
  </div>
);

export default function Login() {
  const [user, setUser] = useState(null);

  const handleLogin = (data) => {
    setUser(data.email);
  };

  return (
    <div className="min-h-screen bg-white text-black">
      <section className="grid md:grid-cols-2 gap-10 items-center min-h-screen px-5vw py-10vh">
        {/* Hero */}
        <div className="space-y-8 animate-slideUp">
          <h1 className="font-serif text-5xl md:text-8xl leading-none">TaskFlow</h1>
          <p className="text-xl max-w-md">
            Sign in to manage your tasks with clarity and monochrome precision.
          </p>
          <img
            src="https://images.unsplash.com/photo-1497366216548-37526070297c?w=1200&h=800&fit=crop&auto=format"
            alt="Minimalist office setup"
            className="w-full h-64 object-cover border-2 border-black"
            onError={(e) => {
              e.target.onerror = null;
              e.target.src = 'https://placehold.co/1200x800/eaeaea/111?text=TaskFlow';
            }}
          />
        </div>

        {/* Login Card */}
        <div className="border-2 border-black p-10 space-y-8">
          <h2 className="font-serif text-4xl">Login</h2>
          <LoginForm onLogin={handleLogin} />
          {user && (
            <p className="text-green-700">Welcome back, {user}.</p>
          )}
        </div>
      </section>

      {/* Decorative Task List */}
      <section className="px-5vw pb-10vh space-y-4">
        <h3 className="font-serif text-3xl mb-6">Today’s Tasks</h3>
        <TaskCard done text="Review project brief" />
        <TaskCard done text="Email stakeholders" />
        <TaskCard done={false} text="Deploy new features" />
        <TaskCard done={false} text="Plan next sprint" />
      </section>

      <style jsx>{`
        @keyframes slideUp {
          from { opacity: 0; transform: translateY(20px); }
          to { opacity: 1; transform: translateY(0); }
        }
        .animate-slideUp {
          animation: slideUp 0.8s ease-out both;
        }
        .px-5vw { padding-left: 5vw; padding-right: 5vw; }
        .py-10vh { padding-top: 10vh; padding-bottom: 10vh; }
      `}</style>
    </div>
  );
}